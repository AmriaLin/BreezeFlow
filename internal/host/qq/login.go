package qq

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// LoginAccount is one remembered account reported by QQ's login service.
type LoginAccount struct {
	UIN          string
	NickName     string
	IsQuickLogin bool
	IsAutoLogin  bool
	IsUserLogin  bool
}

func anyUIN(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case float64:
		return strconv.FormatInt(int64(x), 10)
	case json.Number:
		return x.String()
	case nil:
		return ""
	default:
		s := fmt.Sprint(x)
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return strconv.FormatInt(int64(f), 10)
		}
		return strings.TrimSpace(s)
	}
}

func anyBool(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case float64:
		return x != 0
	case string:
		return x == "true" || x == "1"
	case nil:
		return false
	default:
		return false
	}
}

// LoginListRaw returns the raw getLoginList reply for diagnostics.
func (s *Service) LoginListRaw(ctx context.Context) (any, error) {
	var out any
	err := s.Call("loginList").Do(ctx, &out)
	return out, err
}

// LoginList returns the accounts remembered by QQ (getLoginList).
func (s *Service) LoginList(ctx context.Context) ([]LoginAccount, error) {
	var raw []map[string]any
	if err := s.Call("loginList").Do(ctx, &raw); err != nil {
		return nil, err
	}
	out := make([]LoginAccount, 0, len(raw))
	for _, it := range raw {
		acc := LoginAccount{
			UIN:          anyUIN(it["uin"]),
			NickName:     anyUIN(it["nickName"]),
			IsQuickLogin: anyBool(it["isQuickLogin"]),
			IsAutoLogin:  anyBool(it["isAutoLogin"]),
			IsUserLogin:  anyBool(it["isUserLogin"]),
		}
		out = append(out, acc)
	}
	return out, nil
}

// QuickLogin logs in with the remembered session of uin and returns the native result.
func (s *Service) QuickLogin(ctx context.Context, uin string) (any, error) {
	var out any
	err := s.Call("quickLogin", uin).Do(ctx, &out)
	return out, err
}

// AbortLogin stops the active login polling.
func (s *Service) AbortLogin(ctx context.Context) error {
	var out any
	return s.Call("loginAbort").Do(ctx, &out)
}

// SetAutoLogin toggles QQ's own auto-login and remember-password switches.
func (s *Service) SetAutoLogin(ctx context.Context, on bool) error {
	var out any
	return s.Call("loginAuto", on).Do(ctx, &out)
}

// SetAutoLoginSwitch toggles the persistent login-page auto-login checkbox.
func (s *Service) SetAutoLoginSwitch(ctx context.Context, on bool) error {
	var out any
	return s.Call("autoLoginSwitch", on).Do(ctx, &out)
}
