package auth

import (
	"context"
	"testing"

	"auth-core/pkg/users"
)

func TestRegisterAndLogin(t *testing.T) {
	ctx := context.Background()

	store := users.NewMemoryStore()
	service, err := NewService(store, Config{
		TokenSecret: "test-secret",
	})

	if err != nil {
		t.Fatal(err)
	}

	registerResp, err := service.Register(ctx, RegisterInput{
		Email:    "test@example.com",
		Password: "password123",
	})

	if err != nil {
		t.Fatal(err)
	}

	if registerResp.AccessToken == "" {
		t.Fatal("expected access token")
	}

	loginResp, err := service.Login(ctx, LoginInput{
		Email:    "test@example.com",
		Password: "password123",
	})

	if err != nil {
		t.Fatal(err)
	}

	if loginResp.AccessToken == "" {
		t.Fatal("expected login access token")
	}
}
