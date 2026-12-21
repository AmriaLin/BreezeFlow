package manager

import (
	"context"
	"strconv"
	"strings"
	"time"

	"obrt/internal/host/qq"
)

// controlLogin drives QQ's native login service after the hook is up.
// It runs once per capture attach and never blocks the event pipe.
func (l *qqLink) controlLogin(ctx context.Context, svc *qq.Service, mode string, auto *bool, targetUIN int64, pid uint32) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		mode = "default"
	}
	if svc == nil {
		return
	}
	if pid != 0 {
		svc.SetGoqTargetPID(pid)
	}
	if mode == "default" && auto == nil {
		return
	}
	if mode != "quick" && mode != "manual" && mode != "default" {
		if l.log != nil {
			l.log.Warnf("login control: unsupported mode %q", mode)
		}
		return
	}
	logf := func(format string, args ...any) {
		if l.log != nil {
			l.log.Infof("login control: "+format, args...)
		}
	}
	warnf := func(format string, args ...any) {
		if l.log != nil {
			l.log.Warnf("login control: "+format, args...)
		}
	}
	if mode != "default" {
		logf("started mode=%s uin=%d pid=%d", mode, targetUIN, pid)
		deadline := time.Now().Add(90 * time.Second)
		var accounts []qq.LoginAccount
		var emptySince time.Time
		lastLog := time.Time{}
		for {
			if ctx.Err() != nil {
				return
			}
			cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			list, err := svc.LoginList(cctx)
			cancel()
			if err == nil {
				accounts = list
				if len(list) > 0 {
					break
				}
				if emptySince.IsZero() {
					emptySince = time.Now()
				}
				if time.Since(emptySince) >= 30*time.Second {
					warnf("loginList still empty after 30s, continuing")
					break
				}
			}
			if time.Now().After(deadline) {
				if err != nil {
					warnf("login service not ready after 90s: %v", err)
				} else {
					warnf("login account list empty after 90s")
				}
				return
			}
			if time.Since(lastLog) > 3*time.Second {
				lastLog = time.Now()
				if err != nil {
					logf("waiting for login service: %v", err)
				} else {
					logf("waiting for remembered account list")
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(250 * time.Millisecond):
			}
		}
		target := strconv.FormatInt(targetUIN, 10)
		var acct *qq.LoginAccount
		names := make([]string, 0, len(accounts))
		for i := range accounts {
			names = append(names, accounts[i].UIN)
			if targetUIN > 0 && accounts[i].UIN == target {
				acct = &accounts[i]
			}
		}
		logf("login service ready, accounts=%s", strings.Join(names, ","))
		switch mode {
		case "quick":
			if targetUIN <= 0 {
				warnf("quick mode requires a configured instance uin")
			} else if len(accounts) == 0 {
				warnf("remembered login list is empty; quickLogin skipped")
			} else if acct == nil {
				warnf("target uin %s is not in the remembered login list; quickLogin skipped", target)
			} else if acct.IsUserLogin {
				logf("target uin %s is already logged in", target)
			} else {
				if err := svc.AbortLogin(ctx); err != nil {
					warnf("abort current login attempt: %v", err)
				}
				res, err := svc.QuickLogin(ctx, target)
				if err != nil {
					warnf("quickLogin(%s) failed: %v", target, err)
				} else {
					logf("quickLogin(%s) result=%v", target, res)
				}
			}
		case "manual":
			if err := svc.AbortLogin(ctx); err != nil {
				warnf("abort current login attempt: %v", err)
			} else {
				logf("manual mode: login window left to the operator")
			}
		}
	}
	if auto != nil {
		// The setting service only exists after login; retry in the background
		// so the persisted switch still lands when quick login starts a session.
		go func(on bool) {
			deadline := time.Now().Add(60 * time.Second)
			for {
				if ctx.Err() != nil || time.Now().After(deadline) {
					warnf("setAutoLoginSwitch(%v) not applied before timeout", on)
					return
				}
				if err := svc.SetAutoLoginSwitch(ctx, on); err != nil {
					select {
					case <-ctx.Done():
						return
					case <-time.After(2 * time.Second):
					}
					continue
				}
				logf("setAutoLoginSwitch(%v) applied", on)
				if err := svc.SetAutoLogin(ctx, on); err != nil {
					warnf("setAutoLogin(%v) failed: %v", on, err)
				} else {
					logf("setAutoLogin(%v) applied", on)
				}
				return
			}
		}(*auto)
	}
}
