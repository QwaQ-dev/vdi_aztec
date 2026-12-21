package node

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

// "VDI-MSG-V1": operator-to-operator message authentication. A different domain from
// attestations and reports, so no signature from one context verifies in another.
var msgDomain = [16]byte{'V', 'D', 'I', '-', 'M', 'S', 'G', '-', 'V', '1'}

const maxBody = 2 << 20

// Envelope authenticates one request: who sent it, for which operator set, when, what
// kind of message, and (via the digest) exactly which body bytes.
type Envelope struct {
	Type  string `json:"type"`
	From  uint8  `json:"from"`
	SetID uint32 `json:"set_id"`
	Ts    int64  `json:"ts"`
	Body  []byte `json:"body"` // base64 in JSON: the exact signed bytes survive transport
	S     string `json:"s"`
	E     string `json:"e"`
}

func envelopeDigest(typ string, from uint8, setID uint32, ts int64, body []byte) *big.Int {
	b := make([]byte, 0, 93)
	b = append(b, msgDomain[:]...)
	b = append(b, from)
	b = binary.BigEndian.AppendUint32(b, setID)
	b = binary.BigEndian.AppendUint64(b, uint64(ts))
	th := sha256.Sum256([]byte(typ))
	bh := sha256.Sum256(body)
	b = append(b, th[:]...)
	b = append(b, bh[:]...)
	return attest.Poseidon2Hash(attest.Pack31(b))
}

// seal marshals v and signs it as a message of the given type.
func (n *Node) seal(typ string, v any) ([]byte, error) {
	body, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	env := Envelope{Type: typ, From: n.id, SetID: n.set.ID, Ts: n.now().Unix(), Body: body}
	s, e, err := attest.SchnorrSign(n.sk, envelopeDigest(typ, env.From, env.SetID, env.Ts, body))
	if err != nil {
		return nil, err
	}
	env.S, env.E = hexInt(s), hexInt(e)
	return json.Marshal(env)
}

type apiError struct {
	Status int    `json:"-"`
	Code   string `json:"code"`
	Msg    string `json:"error"`
}

func (e *apiError) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Msg) }

// open reads and authenticates a request. Only members of the current operator set with a
// valid signature and a fresh timestamp pass.
func (n *Node) open(w http.ResponseWriter, r *http.Request, typ string) (*Envelope, *apiError) {
	if r.Method != http.MethodPost {
		return nil, &apiError{http.StatusMethodNotAllowed, "method", "POST only"}
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		return nil, &apiError{http.StatusRequestEntityTooLarge, "too_large", "request body too large"}
	}
	var env Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, &apiError{http.StatusBadRequest, "bad_json", "malformed envelope"}
	}
	if env.Type != typ {
		return nil, &apiError{http.StatusBadRequest, "bad_type", "unexpected message type"}
	}
	if env.SetID != n.set.ID {
		return nil, &apiError{http.StatusUnauthorized, "wrong_set", "operator set mismatch"}
	}
	op, ok := n.set.Get(env.From)
	if !ok {
		return nil, &apiError{http.StatusUnauthorized, "unknown_operator", "sender is not in the operator set"}
	}
	skew := n.now().Unix() - env.Ts
	if skew < 0 {
		skew = -skew
	}
	if skew > int64(n.authSkew.Seconds()) {
		return nil, &apiError{http.StatusUnauthorized, "stale_message", "timestamp outside the allowed window"}
	}
	s, err1 := parseHexInt(env.S)
	e, err2 := parseHexInt(env.E)
	if err := errors.Join(err1, err2); err != nil {
		return nil, &apiError{http.StatusUnauthorized, "bad_signature", "malformed signature"}
	}
	if !attest.SchnorrVerify(op.PK, s, e, envelopeDigest(env.Type, env.From, env.SetID, env.Ts, env.Body)) {
		return nil, &apiError{http.StatusUnauthorized, "bad_signature", "signature does not verify"}
	}
	return &env, nil
}
