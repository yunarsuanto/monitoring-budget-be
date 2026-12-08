package utils

import (
	"context"

	"github.com/yunarsuanto/tulisanku-be/constants"
	"github.com/yunarsuanto/tulisanku-be/objects"
)

// GetJwtClaimsFromContext function to get jwt claims from context
func GetJwtClaimsFromContext(ctx context.Context) (*objects.JWTClaims, *constants.ErrorResponse) {
	claims, ok := ctx.Value(constants.ClaimsContextKey).(*objects.JWTClaims)
	if !ok {
		return nil, constants.ErrInvalidClaims
	}
	return claims, nil
}
