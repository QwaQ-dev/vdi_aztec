package quorum

import (
	"crypto/sha256"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

// Signature is one operator's Schnorr signature over Poseidon2(payload).
type Signature struct {
	Operator uint8
	S, E     *big.Int
}

type GuardKey struct {
	SetID uint32
	Feed  [32]byte
	Round uint64
}

// Guard is the persistent "one payload per (set, feed, round)" rule. Production
// implementation is SQLite; the claim in Begin MUST be durable before any signature
// leaves the process.
type Guard interface {
	// Begin atomically claims k for payloadHash.
	//   free            -> records the claim, returns (nil, nil): caller may sign
	//   same hash       -> returns the stored signature if Complete was called, else (nil, nil)
	//   different hash  -> returns ErrConflict (caller should store both as evidence)
	Begin(k GuardKey, payloadHash [32]byte) (*Signature, error)
	// Complete stores the signature produced for a claimed key.
	Complete(k GuardKey, sig Signature) error
}

type memEntry struct {
	hash [32]byte
	sig  *Signature
}

// MemGuard is an in-memory Guard for tests. It does NOT survive restarts.
type MemGuard struct {
	mu sync.Mutex
	m  map[GuardKey]*memEntry
}

func NewMemGuard() *MemGuard { return &MemGuard{m: map[GuardKey]*memEntry{}} }

func (g *MemGuard) Begin(k GuardKey, h [32]byte) (*Signature, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	e, ok := g.m[k]
	if !ok {
		g.m[k] = &memEntry{hash: h}
		return nil, nil
	}
	if e.hash != h {
		return nil, ErrConflict
	}
	return e.sig, nil
}

func (g *MemGuard) Complete(k GuardKey, sig Signature) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	e, ok := g.m[k]
	if !ok {
		return fmt.Errorf("quorum: complete without begin")
	}
	e.sig = &sig
	return nil
}

// Voter signs attestations for one operator, behind the Guard.
type Voter struct {
	ID    uint8
	sk    *big.Int
	set   *Set
	guard Guard
}

func NewVoter(id uint8, sk *big.Int, set *Set, guard Guard) (*Voter, error) {
	op, ok := set.Get(id)
	if !ok {
		return nil, fmt.Errorf("%w: %d", ErrUnknownOperator, id)
	}
	pk := attest.SchnorrPublicKey(sk)
	if pk.X.Cmp(op.PK.X) != 0 || pk.Y.Cmp(op.PK.Y) != 0 {
		return nil, fmt.Errorf("%w: secret key does not match operator %d in the set", ErrBadSet, id)
	}
	return &Voter{ID: id, sk: sk, set: set, guard: guard}, nil
}

// Handle is the only entry point the network layer should use: validate the proposal
// against local policy and observation, then sign behind the guard.
func (v *Voter) Handle(pol Policy, own *Report, p *Proposal, now time.Time) (*Signature, error) {
	att, err := ValidateForVote(v.set, pol, v.ID, own, p, now)
	if err != nil {
		return nil, err
	}
	return v.sign(att)
}

func (v *Voter) sign(att *attest.Attestation) (*Signature, error) {
	if att.OperatorSetID != v.set.ID {
		return nil, ErrWrongSet
	}
	payload, err := att.Encode()
	if err != nil {
		return nil, err
	}
	key := GuardKey{SetID: att.OperatorSetID, Feed: att.FeedID, Round: att.RoundID}
	prev, err := v.guard.Begin(key, sha256.Sum256(payload))
	if err != nil {
		return nil, err
	}
	if prev != nil {
		return prev, nil
	}
	digest, err := attest.Digest(payload)
	if err != nil {
		return nil, err
	}
	s, e, err := attest.SchnorrSign(v.sk, digest)
	if err != nil {
		return nil, err
	}
	if !attest.SchnorrVerify(attest.SchnorrPublicKey(v.sk), s, e, digest) {
		return nil, fmt.Errorf("%w: self-verification failed", ErrBadSignature)
	}
	sig := Signature{Operator: v.ID, S: s, E: e}
	if err := v.guard.Complete(key, sig); err != nil {
		return nil, err
	}
	return &sig, nil
}
