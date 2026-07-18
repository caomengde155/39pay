package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	BaseURL  = "https://api.39pay.com"
	MchID    = "M001"
	MchSecret = "your_secret_here"
)

func sign(secret, timestamp, body string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(timestamp + body))
	return hex.EncodeToString(h.Sum(nil))
}

func main() {
	body := map[string]string{
		"mch_id":    MchID,
		"amount":    "1000",
		"currency":  "USD",
		"order_id":  "order_001",
		"notify_url": "https://your-site.com/callback",
	}
	bodyBytes, _ := json.Marshal(body)
	bodyStr := string(bodyBytes)

	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	nonce := "a1b2c3d4e5"
	signature := sign(MchSecret, timestamp, bodyStr)

	req, _ := http.NewRequest("POST", BaseURL+"/api/v1/pay", strings.NewReader(bodyStr))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Timestamp", timestamp)
	req.Header.Set("X-Nonce", nonce)
	req.Header.Set("X-Signature", signature)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	fmt.Printf("Status: %d\n", resp.StatusCode)
	fmt.Printf("Response: %s\n", respBody)
}
