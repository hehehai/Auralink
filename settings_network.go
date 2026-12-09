package main

// Settings → Network: the proxy every request to a provider goes through
// (internal/netx), and a connection test through it. (AudioSmith's
// Network page, without the model mirrors.)

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/netx"
	"github.com/hehehai/Auralink/internal/settings"
	asettings "github.com/hehehai/actnowkit/settings"
)

// netCheck is the result of reaching one host.
type netCheck struct {
	host    string
	ok      bool
	latency time.Duration
	err     string
}

// networkState is the Network page's state.
type networkState struct {
	proxyInfo  string // the proxy requests use, as loadProxyInfo found it
	netChecks  []netCheck
	netTesting bool
}

// netHosts are the hosts the connection test reaches: the default
// providers' (plan D1), then those of the endpoints the user set up.
var netHosts = []string{"https://api.openai.com", "https://openspeech.bytedance.com", "https://dashscope.aliyuncs.com", "https://api.deepseek.com"}

// testHosts are netHosts and the hosts of the endpoints set up on the
// Model services page.
func (a *app) testHosts() []string {
	hosts := slices.Clone(netHosts)
	for _, p := range append(slices.Clone(a.prefs.Providers.ASR), a.prefs.Providers.LLM...) {
		u, err := url.Parse(p.Endpoint)
		if err != nil || u.Host == "" {
			continue
		}
		scheme := "https"
		if u.Scheme == "http" || u.Scheme == "ws" {
			scheme = "http"
		}
		if h := scheme + "://" + u.Host; !slices.Contains(hosts, h) {
			hosts = append(hosts, h)
		}
	}
	return hosts
}

// testNetwork reaches each host through the proxy.
func (a *app) testNetwork() {
	a.netTesting = true
	a.bump()
	client := netx.NewHTTPClient(a.prefs.Network.Proxy, 10*time.Second)
	hosts := a.testHosts()
	a.async(func() {
		out := make([]netCheck, len(hosts))
		var wg sync.WaitGroup
		for i, h := range hosts {
			wg.Go(func() { out[i] = reach(client, h) })
		}
		wg.Wait()
		a.post(func() { a.netChecks, a.netTesting = out, false })
	})
}

// reach asks host for its headers (a HEAD request, 10 s at most); any
// answer below 500 counts as reachable.
var reach = func(client *http.Client, host string) netCheck {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodHead, host, nil)
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		msg := err.Error()
		if i := strings.LastIndex(msg, ": "); i > 0 {
			msg = msg[i+2:]
		}
		return netCheck{host: host, err: msg}
	}
	resp.Body.Close()
	return netCheck{host: host, ok: resp.StatusCode < 500, latency: time.Since(start), err: resp.Status}
}

// loadProxyInfo finds the proxy requests use, in the background (it may
// run scutil).
func (a *app) loadProxyInfo() {
	mode := a.prefs.Network.Proxy
	a.async(func() {
		p := netx.DescribeProxy(mode)
		info := i18n.T("Requests connect directly.")
		if p != "" {
			info = i18n.T("Requests go through %s.", p)
		}
		a.post(func() { a.proxyInfo = info })
	})
}

// networkSettings is Settings → Network.
func (a *app) networkSettings() {

	t := viewTheme()
	if a.proxyInfo == "" {
		a.loadProxyInfo()
	}
	caption(i18n.T("Auralink talks only to the speech and language services you set up. These settings apply to all of them."))
	opts := proxyOptions()
	ui.Row().Key("proxy").Style(s.Wrap(true), s.GapX(px(t, sp4)), s.GapY(px(t, 6)), s.Align(s.Center), s.MinHeight(px(t, 32))).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(px(t, 200)), s.MinWidth(px(t, 140)), s.Gap(px(t, 2))).Children(func() {
			ui.Text(i18n.T("Proxy"))
			ui.Show(
				func() bool { a.rev.Get(); return a.proxyInfo != "" },
				func() {
					ui.Text(func() string { a.rev.Get(); return a.proxyInfo }).Style(s.FontSize(px(t, fsCaption)), s.TextColor(uiTok.Text2)).Selectable()
				},
			)
		})
		ui.Row().Style(s.Wrap(true), s.Gap(px(t, sp2)), s.Align(s.Center), s.Shrink(1), s.MinWidth(0)).Children(func() {
			ui.Select(a.proxyMode, opts).Key("proxy-select").Label(i18n.T("Proxy")).Style(s.Width(px(t, 240))).OnChange(func() {
				val := a.proxyMode.Peek()
				mode := ""
				switch slices.Index(opts, val) {
				case 1:
					mode = settings.ProxyDirect
				case 2:
					mode = strings.TrimSpace(a.proxy.Peek())
					if mode == "" {
						return // until a URL is typed
					}
				}
				a.setShared(asettings.KeyProxy, mode) // family_settings.go
			})
		})
	})
	ui.Show(
		func() bool { return slices.Index(opts, a.proxyMode.Get()) == 2 },
		func() {
			settingRow("proxy-url", i18n.T("Proxy URL"), i18n.T("http://, https:// or socks5://host:port"), func() {
				ui.TextInput(a.proxy).Placeholder("http://127.0.0.1:7890").
					OnSubmit(func() {
						mode := strings.TrimSpace(a.proxy.Peek())
						a.setShared(asettings.KeyProxy, mode)
					}).
					Key("proxy-input").Style(s.Width(px(t, 280))).Label(i18n.T("Proxy URL"))
			})
		},
	)
	a.sharedNote(asettings.KeyProxy)

	sectionTitle(i18n.T("Connection"))
	settingRow("net-test", i18n.T("Test the connection"), i18n.T("Reaches OpenAI, Volcengine (Doubao), Alibaba Cloud Model Studio, DeepSeek and the endpoints you set up, through the proxy above."), func() {
		ui.Show(
			func() bool { a.rev.Get(); return a.netTesting },
			func() { ui.Spinner() },
		)
		ui.Button(i18n.T("Test")).Key("net-test").Disabled(func() bool { a.rev.Get(); return a.netTesting }).OnClick(func() {
			a.testNetwork()
		})
	})
	ui.Dynamic(func() {
		a.rev.Get()
		for _, r := range a.netChecks {
			ui.Row().Key("net-"+r.host).Style(s.Gap(px(t, 8)), s.Align(s.Center)).Children(func() {
				mark, col := icons.CheckCircle, s.Palette.Success
				detail := i18n.T("%d ms", r.latency.Milliseconds())
				if !r.ok {
					mark, col, detail = icons.CloseCircle, s.Palette.Danger, r.err
				}
				ui.Icon(mark.Linear).Style(s.Width(px(t, 14)), s.Height(px(t, 14)), s.TextColor(col), s.NoShrink(true))
				ui.Text(strings.TrimPrefix(r.host, "https://")).Style(s.Width(px(t, 220)), s.SingleLine(true), s.Ellipsis("…"))
				ui.Text(detail).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(px(t, fsCaption)), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
			})
		}
	})
}
