package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Options is the result of parsing the command line. When Interactive is
// true no deployment flags were given and the caller should fall back to the
// promptui flow (GetUserInput).
type Options struct {
	Config         *Config
	Interactive    bool
	DryRun         bool
	JSON           bool
	Redeploy       bool
	DistributionID string
}

// ParseFlags reads os.Args-style arguments. Passing --bucket and --path (or
// --redeploy) switches the tool into non-interactive mode so that scripts and
// AI agents can drive it.
func ParseFlags(args []string) (*Options, error) {
	fs := flag.NewFlagSet("aws-deploy", flag.ContinueOnError)
	var (
		deployType = fs.String("type", "static", "deployment type: static or spa")
		profile    = fs.String("profile", "default", "AWS shared-config profile")
		bucket     = fs.String("bucket", "", "S3 bucket name (globally unique)")
		path       = fs.String("path", "", "folder containing the website files")
		desc       = fs.String("description", "", "CloudFront distribution description")
		region     = fs.String("region", "us-east-1", "AWS region")
		yes        = fs.Bool("yes", false, "accepted for scripting; non-interactive mode never prompts")
		jsonOut    = fs.Bool("json", false, "print a DEPLOY_RESULT {json} line on success")
		dryRun     = fs.Bool("dry-run", false, "validate the inputs and print the plan without calling AWS")
		redeploy   = fs.Bool("redeploy", false, "re-upload files to an existing bucket and invalidate CloudFront")
		distID     = fs.String("distribution-id", "", "CloudFront distribution ID (required with --redeploy)")
	)
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	_ = yes

	if *bucket == "" && *path == "" && !*redeploy && !*dryRun {
		return &Options{Interactive: true}, nil
	}

	var dt string
	switch strings.ToLower(*deployType) {
	case "static", "1":
		dt = StaticWebsite
	case "spa", "2":
		dt = SPA
	default:
		return nil, fmt.Errorf("--type must be 'static' or 'spa', got %q", *deployType)
	}
	if *bucket == "" {
		return nil, fmt.Errorf("--bucket is required")
	}
	if *path == "" {
		return nil, fmt.Errorf("--path is required")
	}
	if *redeploy && *distID == "" {
		return nil, fmt.Errorf("--distribution-id is required with --redeploy")
	}
	if *desc == "" {
		*desc = fmt.Sprintf("Distribution for %s", *bucket)
	}

	return &Options{
		Config: &Config{
			DeploymentType:        dt,
			ProfileName:           *profile,
			BucketName:            *bucket,
			WebsiteFolderPath:     *path,
			CloudFrontDescription: *desc,
			Region:                *region,
		},
		DryRun:         *dryRun,
		JSON:           *jsonOut,
		Redeploy:       *redeploy,
		DistributionID: *distID,
	}, nil
}

// ValidateSite checks that the website folder exists and has an index.html.
func ValidateSite(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("website folder %q does not exist or is not a directory", path)
	}
	if _, err := os.Stat(filepath.Join(abs, "index.html")); err != nil {
		return fmt.Errorf("no index.html found in %q", path)
	}
	return nil
}
