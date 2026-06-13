package cloudinary

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// BuildSignature builds a Cloudinary upload signature given params and apiSecret.
// Params map must NOT include file or signature itself.
func BuildSignature(params map[string]string, apiSecret string) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if v == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('&')
		}
		fmt.Fprintf(&b, "%s=%s", k, params[k])
	}
	b.WriteString(apiSecret)
	h := sha1.Sum([]byte(b.String()))
	return hex.EncodeToString(h[:])
}

