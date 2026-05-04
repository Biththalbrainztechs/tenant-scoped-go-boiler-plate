package auth

import (
	"time"
)

type JWTToken struct {
	secret          string
	duration        time.Duration
	refreshDuration time.Duration
}

// func New(config *config.Token) (port.TokenService, error) {
// 	durationStr := config.Duration
// 	duration, err := time.ParseDuration(durationStr)
// 	if err != nil {
// 		return nil, err
// 	}

// 	refreshDuration, err := time.ParseDuration(config.Refresh.Duration)
// 	if err != nil {
// 		return nil, fmt.Errorf("invalid refresh token duration: %w", err)
// 	}

// 	if config.Secret == "" {
// 		return nil, errors.New("missing JWT secret")
// 	}

// 	return &JWTToken{
// 		secret:          config.Secret,
// 		duration:        duration,
// 		refreshDuration: refreshDuration,
// 	}, nil
// }

// // CreateToken creates a new JWT token
// func (jt *JWTToken) CreateAccessToken(user *domain.User, sessionID uuid.UUID) (string, error) {

// 	expirationTime := time.Now().Add(jt.duration)

// 	claims := jwt.MapClaims{
// 		"userId":     user.ID,
// 		"roleId":     user.RoleId,
// 		"role_type":  user.Role.RoleType,
// 		"exp":        expirationTime.Unix(),
// 		"session_id": sessionID,
// 	}
// 	if user.Role.RoleType == "ROLE_INSTRUCTOR" {

// 		claims["instructor_profile_id"] = user.InstructorProfileId
// 	}

// 	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

// 	tokenString, err := token.SignedString([]byte(jt.secret))
// 	if err != nil {
// 		return "", errors.New("error creating a token")
// 	}

// 	return tokenString, nil
// }

// func (jt *JWTToken) VerifyAccessToken(tokenString string) (*domain.TokenPayload, error) {
// 	var payload domain.TokenPayload

// 	parsedToken, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
// 		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
// 			return nil, errors.New("unexpected signing method")
// 		}
// 		return []byte(jt.secret), nil
// 	})

// 	if err != nil {

// 		if errors.Is(err, jwt.ErrTokenExpired) {
// 			return nil, errors.New("access token expired")
// 		}

// 		return nil, fmt.Errorf("token validation failed: %w", err)
// 	}

// 	if claims, ok := parsedToken.Claims.(jwt.MapClaims); ok && parsedToken.Valid {

// 		userID, ok := claims["userId"].(string)
// 		roleID, ok2 := claims["roleId"].(string)
// 		roleType, ok3 := claims["role_type"].(string)

// 		if !ok || !ok2 || !ok3 {
// 			return nil, errors.New("invalid token claims")
// 		}

// 		payload = domain.TokenPayload{
// 			UserId:   uuid.MustParse(userID),
// 			RoleId:   uuid.MustParse(roleID),
// 			RoleName: roleType,
// 		}

// 		// Populate SessionID if present in access token claims
// 		if sid, ok := claims["session_id"].(string); ok && sid != "" {
// 			payload.SessionID = uuid.MustParse(sid)
// 		}
// 		if roleType == "ROLE_INSTRUCTOR" {
// 			instructorProfileId, ok := claims["instructor_profile_id"].(string)
// 			if !ok {
// 				return nil, errors.New("missing instructor_profile_id for instructor")
// 			}
// 			payload.InstructorProfileID = uuid.MustParse(instructorProfileId)
// 		}

// 		return &payload, nil
// 	}

// 	return nil, errors.New("invalid token")
// }

// func (jt *JWTToken) CreateRefreshToken(userID, sessionID uuid.UUID) (string, error) {
// 	expirationTime := time.Now().Add(jt.refreshDuration)

// 	claims := jwt.MapClaims{
// 		"userId":    userID.String(),
// 		"sessionId": sessionID.String(),
// 		"exp":       expirationTime.Unix(),
// 	}

// 	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

// 	refreshToken, err := token.SignedString([]byte(jt.secret))
// 	if err != nil {
// 		return "", errors.New("error creating refresh token")
// 	}

// 	return refreshToken, nil
// }

// func (jt *JWTToken) GetRefreshDuration() time.Duration {
// 	return jt.refreshDuration
// }

// func (jt *JWTToken) VerifyRefreshToken(refreshtoken string) (*domain.RefreshTokenPayload, error) {
// 	parsedToken, err := jwt.Parse(refreshtoken, func(token *jwt.Token) (interface{}, error) {
// 		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
// 			return nil, errors.New("unexpected signing method")
// 		}
// 		return []byte(jt.secret), nil
// 	})

// 	if err != nil {
// 		if errors.Is(err, jwt.ErrTokenExpired) {
// 			return nil, errors.New("refresh token expired")
// 		}
// 		return nil, fmt.Errorf("token validation failed: %w", err)
// 	}

// 	if claims, ok := parsedToken.Claims.(jwt.MapClaims); ok && parsedToken.Valid {
// 		userID, ok := claims["userId"].(string)
// 		sessionID, ok2 := claims["sessionId"].(string)

// 		if !ok || !ok2 {
// 			return nil, errors.New("invalid token claims")
// 		}

// 		return &domain.RefreshTokenPayload{
// 			UserId:    uuid.MustParse(userID),
// 			SessionID: uuid.MustParse(sessionID),
// 		}, nil
// 	}

// 	return nil, errors.New("invalid token")
// }
