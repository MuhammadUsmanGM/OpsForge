package commands

import (
	"crypto/tls"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"github.com/MuhammadUsmanGM/OpsForge/cmd"
	"github.com/MuhammadUsmanGM/OpsForge/internal/config"
	"github.com/MuhammadUsmanGM/OpsForge/internal/formatter"
	"github.com/MuhammadUsmanGM/OpsForge/internal/terminal"
)

func init() {
	cmd.Register(&cmd.Command{
		Name:        "cert-expiry",
		Description: "Check SSL/TLS certificate expiry and details",
		Usage:       "devtool cert-expiry [flags] <host:port>",
		Run:         runCertExpiry,
	})
}

// CertInfo holds certificate details for output.
type CertInfo struct {
	Subject        string    `json:"subject"`
	Issuer         string    `json:"issuer"`
	NotBefore      time.Time `json:"not_before"`
	NotAfter       time.Time `json:"not_after"`
	DaysUntilExpiry float64  `json:"days_until_expiry"`
	IsExpired      bool      `json:"is_expired"`
	SerialNumber   string    `json:"serial_number"`
	DNSNames       []string  `json:"dns_names"`
	AlertLevel     string    `json:"alert_level"`
}

func runCertExpiry(args []string) error {
	cfg, _ := config.Load()

	fs := flag.NewFlagSet("cert-expiry", flag.ContinueOnError)
	warnDays := fs.Int("warn-days", cfg.CertMinDaysBeforeExpiry, "Days before expiry to warn")
	format := fs.String("format", cfg.OutputFormat, "Output format: table, json, yaml")
	timeout := fs.Int("timeout", int(cfg.HTTPTimeout.Seconds()), "Connection timeout in seconds")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("host:port is required\nUsage: %s", "devtool cert-expiry [flags] <host:port>")
	}

	addr := fs.Arg(0)
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		// Default to 443 if no port specified
		host = addr
		port = "443"
	}

	terminal.Header("SSL Certificate Information")
	fmt.Printf("Target: %s:%s\n\n", host, port)

	// Connect and get certificate
	conn, err := tls.DialWithDialer(
		&net.Dialer{Timeout: time.Duration(*timeout) * time.Second},
		"tcp",
		net.JoinHostPort(host, port),
		&tls.Config{
			ServerName:         host,
			InsecureSkipVerify: true, // We're inspecting, not validating
		},
	)
	if err != nil {
		return fmt.Errorf("TLS handshake failed: %w", err)
	}
	defer conn.Close()

	certState := conn.ConnectionState()
	if len(certState.PeerCertificates) == 0 {
		return fmt.Errorf("no certificates returned")
	}

	cert := certState.PeerCertificates[0]
	now := time.Now()
	daysUntilExpiry := cert.NotAfter.Sub(now).Hours() / 24

	alertLevel := "ok"
	if cert.NotAfter.Before(now) {
		alertLevel = "expired"
	} else if daysUntilExpiry < float64(*warnDays) {
		alertLevel = "warning"
	}

	info := CertInfo{
		Subject:         cert.Subject.CommonName,
		Issuer:          cert.Issuer.CommonName,
		NotBefore:       cert.NotBefore,
		NotAfter:        cert.NotAfter,
		DaysUntilExpiry: daysUntilExpiry,
		IsExpired:       cert.NotAfter.Before(now),
		SerialNumber:    cert.SerialNumber.String(),
		DNSNames:        cert.DNSNames,
		AlertLevel:      alertLevel,
	}

	// Output based on format
	fmtFlag, err := formatter.ParseFormat(*format)
	if err != nil {
		return err
	}

	switch fmtFlag {
	case formatter.FormatJSON:
		return formatter.Output(os.Stdout, info, formatter.FormatJSON)
	case formatter.FormatYAML:
		return formatter.Output(os.Stdout, info, formatter.FormatYAML)
	default:
		printCertTable(info, *warnDays)
	}

	return nil
}

func printCertTable(info CertInfo, warnDays int) {
	// Alert indicator
	var alertIcon string
	switch info.AlertLevel {
	case "expired":
		alertIcon = terminal.Error("✗ EXPIRED")
	case "warning":
		alertIcon = terminal.Warning("⚠ EXPIRING SOON")
	default:
		alertIcon = terminal.Success("✓ VALID")
	}

	fmt.Printf("  Status:       %s\n", alertIcon)
	fmt.Printf("  Subject:      %s\n", terminal.Colorize(info.Subject, terminal.CodeBold))
	fmt.Printf("  Issuer:       %s\n", info.Issuer)
	fmt.Println()

	// Dates
	fmt.Printf("  Issued:       %s\n", info.NotBefore.Format("2006-01-02"))
	fmt.Printf("  Expires:      %s\n", info.NotAfter.Format("2006-01-02"))

	if info.IsExpired {
		daysAgo := -info.DaysUntilExpiry
		fmt.Printf("  Expired:      %s (%.0f days ago)\n",
			terminal.Colorize(fmt.Sprintf("%.0f days", info.DaysUntilExpiry), terminal.BrightRed), daysAgo)
	} else {
		color := terminal.DurationColor(info.DaysUntilExpiry * 24 * 60 * 60 * 1000)
		daysStr := fmt.Sprintf("%.0f days", info.DaysUntilExpiry)
		if !terminal.ColorsEnabled {
			fmt.Printf("  Days Left:    %s\n", daysStr)
		} else {
			fmt.Printf("  Days Left:    %s%s%s\n", color, daysStr, terminal.Reset)
		}

		if info.DaysUntilExpiry < float64(warnDays) {
			fmt.Printf("  Warning:      %s\n", terminal.Warning(fmt.Sprintf("Certificate expires in less than %d days!", warnDays)))
		}
	}

	fmt.Println()

	// DNS Names
	if len(info.DNSNames) > 0 {
		fmt.Printf("  DNS Names:    %s\n", strings.Join(info.DNSNames, ", "))
	}

	// Certificate chain
	terminal.Separator()
}
