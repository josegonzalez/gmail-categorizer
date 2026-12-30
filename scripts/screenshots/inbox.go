package main

import (
	"context"
	"time"

	"github.com/josegonzalez/gmail-categorizer/internal/imap"
)

// sampleNow is the fixed current time, so dates never change between runs.
var sampleNow = time.Date(2026, 11, 20, 15, 0, 0, 0, time.UTC)

// sampleGroup is mail from one sender to one address, newest first. Keep names
// and subjects generic, and use only example.com and .example domains. Mail from
// admin@ and hi@ senders is grouped by sender. Give every grouping a different
// number of messages, because groupings of equal size have no fixed order.
type sampleGroup struct {
	to       string
	from     imap.Address
	subjects []string
}

var sampleGroups = []sampleGroup{
	{"notifications", sender("Example Cloud", "no-reply", "cloud.example"), []string{
		"Your weekly usage report",
		"Build #1042 passed",
		"Build #1041 failed",
		"New sign-in to your account",
		"Your invoice is ready",
		"Scheduled maintenance next week",
		"Build #1040 passed",
		"Your access key expires in 7 days",
		"Deployment succeeded",
		"Build #1039 passed",
		"Storage is 80% full",
		"Your monthly summary",
	}},
	{"newsletters", sender("Example Weekly", "editor", "weekly.example"), []string{
		"Five things to read this week",
		"This week's top stories",
		"A look at what is coming next",
		"Your weekend reading list",
		"Reader questions, answered",
		"The most popular articles this month",
		"An interview with the editor",
		"Welcome to the newsletter",
		"Your subscription is confirmed",
		"Tell us what you think",
	}},
	{"shopping", sender("Example Store", "orders", "store.example"), []string{
		"Your order has shipped",
		"Order #1001 confirmed",
		"Rate your recent purchase",
		"Items in your cart",
		"Your order was delivered",
		"Your refund has been processed",
		"Back in stock",
		"Your return label",
		"Thanks for your order",
	}},
	{"code", sender("Example Code", "notifications", "code.example"), []string{
		"[project] Fix flaky test (#12)",
		"[project] Update documentation (#11)",
		"[project] Release v1.2.0",
		"[project] Update dependencies (#10)",
		"[project] New issue: improve error messages",
		"[project] Add contributing guide (#9)",
		"[project] Release v1.1.0",
		"[project] Fix typo in readme (#8)",
	}},
	{"admin", sender("Example Monitor", "admin", "monitor.example"), []string{
		"[Resolved] High response time",
		"[Alert] High response time",
		"[Resolved] Disk space low",
		"[Alert] Disk space low",
		"Weekly uptime report",
		"[Resolved] Service unavailable",
		"[Alert] Service unavailable",
	}},
	{"travel", sender("Example Travel", "bookings", "travel.example"), []string{
		"Your trip is coming up",
		"Your booking is confirmed",
		"Check in for your trip",
		"Your travel receipt",
		"How was your trip?",
		"Plan your next trip",
	}},
	{"bank", sender("Example Bank", "statements", "bank.example"), []string{
		"Your statement is ready",
		"Payment received",
		"Your payment is due soon",
		"Your card was used online",
		"Your settings were updated",
	}},
	{"hi", sender("Example Podcast", "hi", "podcast.example"), []string{
		"New episode: Getting started",
		"New episode: Listener questions",
		"Thanks for subscribing",
		"New episode: Year in review",
	}},
	{"contact", sender("Example Domains", "admin", "domains.example"), []string{
		"Your domain renews soon",
		"Confirm your contact details",
		"Your domain was registered",
	}},
	{"events", sender("Example Events", "tickets", "events.example"), []string{
		"Your tickets are here",
		"Reminder: your event is tomorrow",
	}},
}

// sampleHTML is the body of every sample message.
const sampleHTML = `<div style="max-width:560px;margin:0 auto;font-family:Helvetica,Arial,sans-serif;color:#222">
<h2 style="color:#2f5fd0">Your weekly usage report</h2>
<p>Here is how your projects did this week.</p>
<table style="width:100%;border-collapse:collapse">
<tr><td style="padding:6px;border-bottom:1px solid #ddd">Requests</td><td style="padding:6px;border-bottom:1px solid #ddd;text-align:right">12,345</td></tr>
<tr><td style="padding:6px;border-bottom:1px solid #ddd">Bandwidth</td><td style="padding:6px;border-bottom:1px solid #ddd;text-align:right">10 GB</td></tr>
<tr><td style="padding:6px;border-bottom:1px solid #ddd">Build minutes</td><td style="padding:6px;border-bottom:1px solid #ddd;text-align:right">100</td></tr>
</table>
<p>Thanks,<br>The Example Cloud team</p>
</div>`

func sender(name, mailbox, host string) imap.Address {
	return imap.Address{Name: name, Mailbox: mailbox, Host: host}
}

// sampleMessages returns the sample inbox. The first message has UID 1.
func sampleMessages() []*imap.Message {
	var messages []*imap.Message
	for i, group := range sampleGroups {
		newest := sampleNow.Add(-time.Duration(5+7*i) * time.Hour)
		for j, subject := range group.subjects {
			uid := uint32(len(messages) + 1)
			messages = append(messages, &imap.Message{
				UID:     uid,
				SeqNum:  uid,
				From:    []imap.Address{group.from},
				To:      []imap.Address{{Mailbox: group.to, Host: "example.com"}},
				Subject: subject,
				Date:    newest.Add(-time.Duration(j) * 19 * time.Hour),
			})
		}
	}
	return messages
}

// sampleClient is a read-only imap.Client over the sample inbox. It implements
// only what viewing pages needs; the embedded nil interface panics on the rest.
type sampleClient struct {
	imap.Client
}

func (sampleClient) FetchMessages(ctx context.Context, handler imap.MessageHandler, progress imap.ProgressCallback) error {
	for _, msg := range sampleMessages() {
		if err := handler(msg); err != nil {
			return err
		}
	}
	return nil
}

func (sampleClient) FetchMessageBody(ctx context.Context, uid uint32) (*imap.MessageBody, error) {
	return &imap.MessageBody{HTML: sampleHTML}, nil
}

func (sampleClient) Noop(ctx context.Context) error { return nil }
