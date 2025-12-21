package utils

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func GenerateSimpleToken(userID uint) string {
	expiry := time.Now().Add(7 * 24 * time.Hour).Unix()
	randBytes := make([]byte, 6)
	rand.Read(randBytes)
	randomPart := hex.EncodeToString(randBytes)

	token := fmt.Sprintf("%d:%d:%s", userID, expiry, randomPart)
	return base64.StdEncoding.EncodeToString([]byte(token))
}

func VerifySimpleToken(token string) (userID uint, valid bool) {
	decoded, err := base64.StdEncoding.DecodeString(token)
	if err != nil {
		return 0, false
	}

	parts := strings.Split(string(decoded), ":")
	if len(parts) != 3 {
		return 0, false
	}

	uid, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return 0, false
	}

	expiry, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, false
	}

	if time.Now().Unix() > expiry {
		return 0, false
	}

	return uint(uid), true
}
