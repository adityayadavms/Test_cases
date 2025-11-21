package main

import (
	"os"
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
)


func newTestUser() User {
	return User{
		ID:       primitive.NewObjectID(),
		Email:    "test@example.com",
		Password: "hashed-password",
		Name:     "Test User",
		UserType: "brand",
	}
}

func TestGenerateAndValidateJWT_Success(t *testing.T) {
	
	_ = os.Setenv("JWT_SECRET", "test-secret-key") 

	user := newTestUser()

	
	token, err := generateJWT(user)
	if err != nil {
		t.Fatalf("generateJWT returned error: %v", err)
	}
	if token == "" {
		t.Fatalf("expected non-empty token")
	}

	claims, err := validateJWT(token)
	if err != nil {
		t.Fatalf("validateJWT returned error: %v", err)
	}

	
	if claims.UserID != user.ID.Hex() {
		t.Errorf("expected UserID %s, got %s", user.ID.Hex(), claims.UserID)
	}
	if claims.Email != user.Email {
		t.Errorf("expected Email %s, got %s", user.Email, claims.Email)
	}
	if claims.UserType != user.UserType {
		t.Errorf("expected UserType %s, got %s", user.UserType, claims.UserType)
	}
}

func TestValidateJWT_InvalidSecret(t *testing.T) {
	
	_ = os.Setenv("JWT_SECRET", "secret-1")
	user := newTestUser()
	token, err := generateJWT(user)
	if err != nil {
		t.Fatalf("generateJWT returned error: %v", err)
	}

	
	_ = os.Setenv("JWT_SECRET", "different-secret")

	
	_, err = validateJWT(token)

	
	if err == nil {
		t.Fatalf("expected error when validating token with wrong secret, got nil")
	}
}
