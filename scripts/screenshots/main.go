// Command screenshots regenerates the web UI screenshots in the README. It
// serves the real web UI over a made-up inbox with a fixed clock, so no mail
// account is involved, and captures each page with a local Chrome.
//
// Run it with "make screenshots".
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http/httptest"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"

	"github.com/josegonzalez/gmail-categorizer/internal/imap"
	"github.com/josegonzalez/gmail-categorizer/internal/triage"
	"github.com/josegonzalez/gmail-categorizer/internal/web"
)

// shot is one screenshot to capture.
type shot struct {
	file   string
	path   string
	scheme string // the system color scheme: light or dark
	width  int64
	height int64
	scale  float64
	mobile bool
}

var shots = []shot{
	{file: "groupings.png", path: "/", scheme: "light", width: 1280, height: 800, scale: 2},
	{file: "groupings-dark.png", path: "/", scheme: "dark", width: 1280, height: 800, scale: 2},
	{file: "grouping.png", path: "/groupings/notifications@example.com", scheme: "light", width: 1280, height: 800, scale: 2},
	{file: "message.png", path: "/groupings/notifications@example.com/messages/1", scheme: "light", width: 1280, height: 800, scale: 2},
	{file: "mobile.png", path: "/", scheme: "light", width: 390, height: 844, scale: 3, mobile: true},
}

func main() {
	out := flag.String("out", ".github/assets/screenshots", "directory to write the screenshots to")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := run(ctx, *out); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, out string) error {
	server, err := newSampleServer(ctx)
	if err != nil {
		return err
	}
	ts := httptest.NewServer(server.Handler())
	defer ts.Close()

	if err := os.MkdirAll(out, 0755); err != nil {
		return err
	}

	// The message body is a sandboxed iframe. Chrome isolates those in their own
	// process, where the emulated scale is not applied and the mail is laid out
	// at the wrong width.
	// Drawing without the GPU keeps the smoothing of curves the same every run.
	allocator, cancelAllocator := chromedp.NewExecAllocator(ctx, append(
		chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("disable-features", "Translate,IsolateSandboxedIframes"),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-gpu-rasterization", true),
	)...)
	defer cancelAllocator()
	browser, cancel := chromedp.NewContext(allocator)
	defer cancel()
	// Start the browser without a deadline: one set here would close it.
	if err := chromedp.Do(browser); err != nil {
		return fmt.Errorf("starting Chrome, which must be installed: %w", err)
	}

	for _, s := range shots {
		png, err := capture(browser, ts.URL, s)
		if err != nil {
			return fmt.Errorf("capturing %s: %w", s.file, err)
		}
		path := filepath.Join(out, s.file)
		if err := os.WriteFile(path, png, 0644); err != nil {
			return err
		}
		fmt.Println(path)
	}
	return nil
}

// newSampleServer returns a loaded web UI server over the sample inbox.
func newSampleServer(ctx context.Context) (*web.Server, error) {
	session := web.NewSession(
		func(ctx context.Context) (imap.Client, *imap.MailboxInfo, error) {
			return sampleClient{}, &imap.MailboxInfo{Name: "INBOX", UIDValidity: 1}, nil
		},
		func(client imap.Client) triage.Triager {
			return triage.NewTriager(client, []string{"admin@", "hi@"})
		},
	)
	server, err := web.NewServer(session, web.Options{
		Username: "you@example.com",
		Now:      func() time.Time { return sampleNow },
		Logger:   log.New(io.Discard, "", 0),
	})
	if err != nil {
		return nil, err
	}
	return server, server.Load(ctx)
}

func capture(ctx context.Context, baseURL string, s shot) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	viewport := []chromedp.EmulateViewportOption{chromedp.EmulateScale(s.scale)}
	if s.mobile {
		viewport = append(viewport, chromedp.EmulateMobile, chromedp.EmulateTouch, chromedp.EmulatePortrait)
	}

	if err := chromedp.Do(ctx,
		chromedp.EmulateViewport(s.width, s.height, viewport...),
		emulateColorScheme(s.scheme),
		chromedp.Navigate(baseURL+s.path),
		chromedp.WaitReady("main"),
	); err != nil {
		return nil, err
	}
	return chromedp.Run(ctx, chromedp.CaptureScreenshot())
}

func emulateColorScheme(scheme string) chromedp.Action[chromedp.Void] {
	return func(ctx context.Context, t *chromedp.Target) (chromedp.Void, error) {
		_, err := cdp.Call(ctx, t, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
			Features: []*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: scheme}},
		})
		return chromedp.Void{}, err
	}
}
