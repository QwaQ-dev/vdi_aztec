package quorum

import "errors"

var (
	ErrBadSet             = errors.New("quorum: bad operator set")
	ErrBadPolicy          = errors.New("quorum: bad policy")
	ErrWrongSet           = errors.New("quorum: operator set mismatch")
	ErrWrongFeed          = errors.New("quorum: feed mismatch")
	ErrWrongRound         = errors.New("quorum: round mismatch")
	ErrWrongLeader        = errors.New("quorum: proposal not from the round leader")
	ErrStale              = errors.New("quorum: stale or too far in the future")
	ErrNotEnoughReports   = errors.New("quorum: not enough reports")
	ErrDuplicateOperator  = errors.New("quorum: duplicate operator")
	ErrUnknownOperator    = errors.New("quorum: unknown operator")
	ErrBadReport          = errors.New("quorum: malformed report")
	ErrBadSignature       = errors.New("quorum: invalid signature")
	ErrNoLocalObservation = errors.New("quorum: no local observation for this round")
	ErrDeviation          = errors.New("quorum: proposed value too far from local observation")
	ErrConflict           = errors.New("quorum: already signed a different payload for this feed and round")
	ErrDuplicateSignature = errors.New("quorum: duplicate signature from the same operator")
	ErrBelowThreshold     = errors.New("quorum: below threshold")
)
