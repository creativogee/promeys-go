package token

import "errors"

var (
	// ErrTokenNotFound is returned when a token is not found.
	ErrTokenNotFound = errors.New("token not found")

	// ErrTokenExpired is returned when a token has expired.
	ErrTokenExpired = errors.New("token has expired")

	// ErrTokenAlreadyRedeemed is returned when a token has already been redeemed.
	ErrTokenAlreadyRedeemed = errors.New("token already redeemed")

	// ErrTokenCancelled is returned when a token has been cancelled.
	ErrTokenCancelled = errors.New("token has been cancelled")

	// ErrSelfRedemption is returned when trying to redeem own token.
	ErrSelfRedemption = errors.New("cannot redeem own token")

	// ErrUnauthorizedRedemption is returned when not authorized to redeem a directed token.
	ErrUnauthorizedRedemption = errors.New("not authorized to redeem this token")

	// ErrInvalidTokenCode is returned when the token code format is invalid.
	ErrInvalidTokenCode = errors.New("invalid token code format")

	// ErrRequestNotFound is returned when a token request is not found.
	ErrRequestNotFound = errors.New("token request not found")

	// ErrRequestAlreadyActioned is returned when a request has already been actioned.
	ErrRequestAlreadyActioned = errors.New("request already actioned")

	// ErrUnauthorizedAction is returned when not authorized to action a request.
	ErrUnauthorizedAction = errors.New("not authorized to action this request")

	// ErrMaxRejectionsReached is returned when maximum rejections are reached.
	ErrMaxRejectionsReached = errors.New("maximum rejections reached for this token")

	// ErrCooldownActive is returned when the request cooldown period is active.
	ErrCooldownActive = errors.New("please wait before requesting again")

	// ErrBusinessCannotGenerate is returned when a business tries to generate a token.
	ErrBusinessCannotGenerate = errors.New("businesses cannot generate tokens")

	// ErrInsufficientKYC is returned when KYC level is insufficient for the amount.
	ErrInsufficientKYC = errors.New("insufficient KYC level for this amount")

	// ErrInsufficientBalance is returned when wallet balance is insufficient.
	ErrInsufficientBalance = errors.New("insufficient balance")

	// ErrWalletNotFound is returned when wallet is not found.
	ErrWalletNotFound = errors.New("wallet not found")

	// ErrLienNotFound is returned when expected lien is missing.
	ErrLienNotFound = errors.New("token lien not found")

	// ErrLienMismatch is returned when lien doesn't match token.
	ErrLienMismatch = errors.New("token lien mismatch")

	// ErrLienAlreadyReleased is returned when lien was already released.
	ErrLienAlreadyReleased = errors.New("token lien already released")

	// ErrTokenTerminal is returned when token is already in terminal state.
	ErrTokenTerminal = errors.New("token is already in terminal state")

	// ErrTokenRevoked is returned when token has been revoked.
	ErrTokenRevoked = errors.New("token has been revoked")
)
