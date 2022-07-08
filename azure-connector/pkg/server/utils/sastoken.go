package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"text/template"
	"time"
)

func ComputeHmac256(message string, secret string) string {
	data, _ := base64.StdEncoding.DecodeString(secret)
	key := []byte(data)
	h := hmac.New(sha256.New, key)
	h.Write([]byte(message))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func GenerateSasToken(resourceUri string, signingKey string, expiresInMins string, policyName string) string {
	uri := template.URLQueryEscaper(resourceUri)

	duration, _ := strconv.Atoi(expiresInMins)
	expire := time.Now().Add(time.Duration(duration) * time.Minute)
	secs := expire.Unix()
	signed := uri + "\n" + strconv.FormatInt(secs, 10)

	val := ComputeHmac256(signed, signingKey)
	encoded_val := template.URLQueryEscaper(val)

	token := "SharedAccessSignature sr=" + uri + "&sig=" + encoded_val + "&se=" + strconv.FormatInt(secs, 10)
	if len(policyName) > 0 {
		token += "&skn=" + policyName
	}

	return token
}
