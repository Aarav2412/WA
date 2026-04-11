package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
	"github.com/steipete/wacli/internal/config"
	"github.com/steipete/wacli/internal/lock"
	"github.com/steipete/wacli/internal/out"
)

func newDoctorCmd(flags *rootFlags) *cobra.Command {
	var connect bool

	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Diagnostics for store, auth, and search",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := withTimeout(context.Background(), flags)
			defer cancel()

			storeDir := flags.storeDir
			if storeDir == "" {
				storeDir = config.DefaultStoreDir()
			}
			storeDir, _ = filepath.Abs(storeDir)

			// Check lock status independently of opening the app.
			var lockHeld bool
			var lockInfo string
			if b, err := os.ReadFile(filepath.Join(storeDir, "LOCK")); err == nil {
				lockInfo = strings.TrimSpace(string(b))
			}
			if lk, err := lock.Acquire(storeDir); err == nil {
				_ = lk.Release()
			} else {
				lockHeld = true
			}

			// Open app in best-effort mode: a corrupted or missing store should
			// not prevent the user from seeing STORE/LOCKED/AUTHENTICATED output.
			var appErr string
			a, lk, err := newApp(ctx, flags, connect, true)
			if err != nil {
				appErr = err.Error()
			} else {
				defer closeApp(a, lk)
			}

			// Auth info — only available when app opened successfully.
			var authed bool
			var connected bool
			var linkedJID string
			if a != nil {
				if err := a.OpenWA(); err == nil {
					authed = a.WA().IsAuthed()
					if authed {
						linkedJID = a.WA().LinkedJID()
					}
				}
				if connect && authed {
					if err := a.Connect(ctx, false, nil); err == nil {
						connected = true
					}
				}
			}

			// FTS status.
			ftsEnabled := a != nil && a.DB().HasFTS()

			// Store stats — best-effort.
			type storeStats struct {
				Messages   int64  `json:"messages"`
				Chats      int64  `json:"chats"`
				Contacts   int64  `json:"contacts"`
				LastSyncAt string `json:"last_sync_at,omitempty"`
			}
			var stats storeStats
			if a != nil {
				if s, err := a.DB().Stats(); err == nil {
					stats.Messages = s.Messages
					stats.Chats = s.Chats
					stats.Contacts = s.Contacts
					if s.LastMsgTS > 0 {
						stats.LastSyncAt = time.Unix(s.LastMsgTS, 0).UTC().Format(time.RFC3339)
					}
				}
			}

			type report struct {
				StoreDir   string     `json:"store_dir"`
				LockHeld   bool       `json:"lock_held"`
				LockInfo   string     `json:"lock_info,omitempty"`
				Authed     bool       `json:"authenticated"`
				LinkedJID  string     `json:"linked_jid,omitempty"`
				Connected  bool       `json:"connected"`
				FTSEnabled bool       `json:"fts_enabled"`
				Stats      storeStats `json:"store"`
				StoreError string     `json:"store_error,omitempty"`
			}

			rep := report{
				StoreDir:   storeDir,
				LockHeld:   lockHeld,
				LockInfo:   lockInfo,
				Authed:     authed,
				LinkedJID:  linkedJID,
				Connected:  connected,
				FTSEnabled: ftsEnabled,
				Stats:      stats,
				StoreError: appErr,
			}

			if flags.asJSON {
				return out.WriteJSON(os.Stdout, rep)
			}

			w := tabwriter.NewWriter(os.Stdout, 2, 4, 2, ' ', 0)
			fmt.Fprintf(w, "STORE\t%s\n", rep.StoreDir)
			fmt.Fprintf(w, "LOCKED\t%v\n", rep.LockHeld)
			if rep.LockHeld && rep.LockInfo != "" {
				fmt.Fprintf(w, "LOCK_INFO\t%s\n", rep.LockInfo)
			}
			fmt.Fprintf(w, "AUTHENTICATED\t%v\n", rep.Authed)
			if rep.LinkedJID != "" {
				fmt.Fprintf(w, "LINKED_JID\t%s\n", rep.LinkedJID)
			}
			fmt.Fprintf(w, "CONNECTED\t%v\n", rep.Connected)
			fmt.Fprintf(w, "FTS5\t%v\n", rep.FTSEnabled)
			if rep.Stats.Messages > 0 || rep.Authed {
				fmt.Fprintf(w, "MESSAGES\t%d\n", rep.Stats.Messages)
				fmt.Fprintf(w, "CHATS\t%d\n", rep.Stats.Chats)
				fmt.Fprintf(w, "CONTACTS\t%d\n", rep.Stats.Contacts)
				if rep.Stats.LastSyncAt != "" {
					fmt.Fprintf(w, "LAST_SYNC\t%s\n", rep.Stats.LastSyncAt)
				}
			}
			_ = w.Flush()

			if rep.StoreError != "" {
				fmt.Fprintf(os.Stdout, "\nERROR: store could not be opened: %s\n", rep.StoreError)
				fmt.Fprintln(os.Stdout, "Tip: check that the store directory exists and is not corrupted.")
			}
			if rep.LockHeld {
				fmt.Fprintln(os.Stdout, "\nTip: stop the running `wacli sync` before running write operations.")
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&connect, "connect", false, "try connecting to WhatsApp (requires store lock)")
	return cmd
}
