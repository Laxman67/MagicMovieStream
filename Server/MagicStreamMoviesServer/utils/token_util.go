package utils

import (
	"context"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/laxman67/MagicStreamMovies/Server/MagicStreamMoviesServer/MagicStreamMoviesServer/database"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Define custom claims by embedding RegisteredClaims
type SignedDetails struct {
	Email     string
	FirstName string
	LastName  string
	Role      string
	UserId    string
	jwt.RegisteredClaims
}

var SECRET_KEY = os.Getenv("SECRET_KEY")
var REFREST_TOKEN_SECRET_KEY = os.Getenv("REFREST_TOKEN_SECRET_KEY")
var userCollection *mongo.Collection = database.OpenCollection("users")

func GenerateAllTokens(email, firstName, LastName, role, userId string) (string, string, error) {

	token_claims := SignedDetails{
		Email:     email,
		FirstName: firstName,
		LastName:  LastName,
		Role:      role,
		UserId:    userId,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "MagicStream",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	// Create token with HS256 signing method and claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, token_claims)
	signedToken, err := token.SignedString([]byte(SECRET_KEY))

	if err != nil {
		// Token,RefereshToken,ErrorObject
		return "", "", err
	}

	// Refresh token

	refresh_token_claims := SignedDetails{
		Email:     email,
		FirstName: firstName,
		LastName:  LastName,
		Role:      role,
		UserId:    userId,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "MagicStream",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	// Create token with HS256 signing method and claims

	refresh_token := jwt.NewWithClaims(jwt.SigningMethodHS256, refresh_token_claims.RegisteredClaims)
	signedRefreshToken, err := refresh_token.SignedString([]byte(REFREST_TOKEN_SECRET_KEY))

	if err != nil {
		// Token,RefereshToken,ErrorObject
		return "", "", err
	}

	return signedToken, signedRefreshToken, nil

}

func UpdateAllTokensToDB(userId, token, refreshToken string) (err error) {
	var ctx, cancel = context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	updateAt, err := time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))

	updateData := bson.M{
		"$set": bson.M{
			"token":         token,
			"refresh_token": refreshToken,
			"update_at":     updateAt,
		},
	}

	// Saving the token and refresh token in DB -> userId required
	_, err = userCollection.UpdateOne(ctx, bson.M{"user_id": userId}, updateData)

	if err != nil {
		return nil

	}
	return nil
}
