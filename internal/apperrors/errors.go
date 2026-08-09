// Package apperrors defines the typed error sentinels shared across the
// FlowTest Local Agent, per the project error model. Handlers must map these
// into safe protocol responses and must never leak internal filesystem
// paths, secrets, or stack traces to the cloud.
package apperrors

import "errors"

var (
	// ErrNotEnrolled indicates the agent has no local credentials and must
	// be enrolled via `flowtest-agent connect` before it can operate.
	ErrNotEnrolled = errors.New("agent is not enrolled")

	// ErrUnauthenticated indicates the cloud rejected agent or enrollment
	// credentials as invalid.
	ErrUnauthenticated = errors.New("unauthenticated")

	// ErrTokenExpired indicates an enrollment token was valid but has
	// expired.
	ErrTokenExpired = errors.New("enrollment token expired")

	// ErrTokenAlreadyUsed indicates an enrollment token was already
	// redeemed and cannot be reused.
	ErrTokenAlreadyUsed = errors.New("enrollment token already used")

	// ErrConnectionUnavailable indicates the cloud gateway could not be
	// reached.
	ErrConnectionUnavailable = errors.New("connection unavailable")

	// ErrCommandExpired indicates a cloud command's expiresAt has passed.
	ErrCommandExpired = errors.New("command expired")

	// ErrDuplicateCommand indicates a command with this ID was already
	// processed.
	ErrDuplicateCommand = errors.New("duplicate command")

	// ErrInvalidMock indicates a mock definition failed validation.
	ErrInvalidMock = errors.New("invalid mock definition")

	// ErrNoMatchingMock indicates no configured mock matched an incoming
	// request.
	ErrNoMatchingMock = errors.New("no matching mock")

	// ErrLocalTargetNotAllowed indicates a requested local/proxy target is
	// not present in the security allowlist.
	ErrLocalTargetNotAllowed = errors.New("local target not allowed")

	// ErrLocalTargetUnavailable indicates a local/proxy target could not be
	// reached.
	ErrLocalTargetUnavailable = errors.New("local target unavailable")

	// ErrTestCancelled indicates a running test was cancelled.
	ErrTestCancelled = errors.New("test cancelled")

	// ErrTestTimeout indicates a running test exceeded its timeout.
	ErrTestTimeout = errors.New("test timed out")

	// ErrPayloadTooLarge indicates an incoming payload exceeded configured
	// size limits.
	ErrPayloadTooLarge = errors.New("payload too large")

	// ErrStorageFull indicates local storage has reached its configured
	// disk usage limit.
	ErrStorageFull = errors.New("local storage full")

	// ErrSecretResolution indicates a referenced secret could not be
	// resolved.
	ErrSecretResolution = errors.New("secret resolution failed")
)
