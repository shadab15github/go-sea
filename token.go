package main

import (
	"fmt"
	"sort"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

func runToken(subject string) error {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":   subject,
		"iss":   "go-sea",
		"aud":   "go-sea-inventory",
		"scope": "inventory:read",
		"iat":   now.Unix(),
		"exp":   now.Add(30 * time.Minute).Unix(),
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret())
	if err != nil {
		return fmt.Errorf("sign token: %w", err)
	}

	fmt.Println(signed)
	return nil
}

func runVerify(raw string) error {
	parsed, err := jwt.Parse(raw, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method %v", t.Header["alg"])
		}
		return secret(), nil
	})
	if err != nil {
		return fmt.Errorf("verify token: %w", err)
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return fmt.Errorf("verify token: unexpected claims type %T", parsed.Claims)
	}

	keys := make([]string, 0, len(claims))
	values := make(map[string]string, len(claims))
	for k, v := range claims {
		keys = append(keys, k)
		switch k {
		case "iat", "exp", "nbf":
			if f, ok := v.(float64); ok {
				values[k] = time.Unix(int64(f), 0).Format(time.RFC3339)
				continue
			}
		}
		values[k] = fmt.Sprint(v)
	}
	sort.Strings(keys)

	fmt.Printf("signature: valid (alg %v)\n\n", parsed.Header["alg"])
	renderKV("Claim", keys, values)
	return nil
}
