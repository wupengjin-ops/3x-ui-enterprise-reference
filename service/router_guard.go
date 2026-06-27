package service

import "strings"

func GetOutboundByEmail(email string) string {
	if strings.HasPrefix(email, "ip-") {
		return email
	}
	return "direct"
}
