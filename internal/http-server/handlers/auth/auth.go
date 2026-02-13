package auth

import (
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"smart-pc-mqtt-auth/internal/config"
	"smart-pc-mqtt-auth/internal/lib/logger/sl"
	"strings"

	"github.com/go-chi/render"
)

type Request struct {
	Username string `json:"username"`
}

type UserInfo struct {
	Sub      string `json:"sub"`
	Scope    string `json:"scope"`
	ClientID string `json:"client_id"`
	Active   bool   `json:"active"`
	Exp      int    `json:"exp"`
}

type Response struct {
	Result   string           `json:"result"`
	ExpireAt int              `json:"expire_at,omitempty"`
	ACL      []config.ACLRule `json:"acl,omitempty"`
}

func New(log *slog.Logger, rules []config.ACLRule) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.auth"

		log := log.With(sl.Op(op), sl.ReqId(r))

		userInfoHeader := r.Header.Get("X-Userinfo")
		if userInfoHeader == "" {
			log.Error("missing user info")
			render.JSON(w, r, responseDeny())
			return
		}

		decoded, err := base64.StdEncoding.DecodeString(userInfoHeader)
		if err != nil {
			log.Error(
				"invalid user info format",
				slog.String("userInfoHeader", userInfoHeader),
			)
			render.JSON(w, r, responseDeny())
			return
		}

		var userInfo UserInfo
		if err := json.Unmarshal(decoded, &userInfo); err != nil {
			log.Error(
				"invalid user info json",
				slog.String("userInfoJson", string(decoded)),
				sl.Err(err),
			)
			render.JSON(w, r, responseDeny())
			return
		}

		log.Debug("got user info", slog.Any("userInfo", userInfo))

		if !userInfo.Active {
			log.Warn("token is not active")
			render.JSON(w, r, responseDeny())
			return
		}

		var req Request
		if err := render.DecodeJSON(r.Body, &req); err != nil {
			log.Error("failed to decode request body", sl.Err(err))
			render.JSON(w, r, responseDeny())
			return
		}

		if req.Username != userInfo.Sub {
			log.Warn(
				"request username does not match the username from userinfo",
				slog.String("requestUsername", req.Username),
			)
			render.JSON(w, r, responseDeny())
			return
		}

		userScopes := strings.Split(userInfo.Scope, " ")

		acl := make([]config.ACLRule, 0, len(rules))
		for _, rule := range rules {
			if !hasRequiredScopes(userScopes, rule.RequiredScopes) {
				continue
			}
			acl = append(acl, rule)
		}

		log.Debug("got acl", slog.Any("acl", acl))

		render.JSON(w, r, Response{
			Result:   "allow",
			ExpireAt: userInfo.Exp,
			ACL:      acl,
		})
	}
}

func hasRequiredScopes(userScopes, requiredScopes []string) bool {
	scopeMap := make(map[string]bool)
	for _, scope := range userScopes {
		scopeMap[scope] = true
	}

	for _, required := range requiredScopes {
		if !scopeMap[required] {
			return false
		}
	}
	return true
}

func responseDeny() Response {
	return Response{
		Result: "deny",
	}
}
