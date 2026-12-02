// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2021-Present The Zarf Authors

package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/zarf-dev/zarf/src/pkg/helpers"
	"github.com/zarf-dev/zarf/src/pkg/pki"
	"github.com/zarf-dev/zarf/src/pkg/zoci"
)

type registryTLSFiles struct {
	caFile   string
	certFile string
	keyFile  string
}

func (files registryTLSFiles) readForPackageSource(source string) (*pki.GeneratedPKI, error) {
	return files.readForOCI(zoci.NormalizeOCISource(source))
}

func (files registryTLSFiles) readForOCI(ref string) (*pki.GeneratedPKI, error) {
	if files == (registryTLSFiles{}) || !helpers.IsOCIURL(ref) {
		return nil, nil
	}
	if (files.certFile == "") != (files.keyFile == "") {
		return nil, fmt.Errorf("registry client certificate and private key must be provided together")
	}
	material := &pki.GeneratedPKI{}
	for _, input := range []struct {
		path  string
		label string
		pem   *[]byte
	}{
		{files.caFile, "CA bundle", &material.CA},
		{files.certFile, "client certificate", &material.Cert},
		{files.keyFile, "client private key", &material.Key},
	} {
		if input.path == "" {
			continue
		}
		pem, err := os.ReadFile(input.path)
		if err != nil {
			return nil, fmt.Errorf("unable to read registry %s: %w", input.label, err)
		}
		*input.pem = pem
	}
	return material, nil
}

func addSourceRegistryTLSFlags(cmd *cobra.Command, v *viper.Viper, opts *registryTLSFiles) {
	fs := cmd.Flags()
	fs.StringVar(&opts.caFile, "source-tls-ca", v.GetString(VPkgSourceTLSCA),
		"Path to a PEM-encoded CA bundle for the source Zarf package registry")
	fs.StringVar(&opts.certFile, "source-tls-cert", v.GetString(VPkgSourceTLSCert),
		"Path to a PEM-encoded client certificate chain for the source Zarf package registry")
	fs.StringVar(&opts.keyFile, "source-tls-key", v.GetString(VPkgSourceTLSKey),
		"Path to a PEM-encoded client private key for the source Zarf package registry")
	cmd.MarkFlagsRequiredTogether("source-tls-cert", "source-tls-key")
}

func addDestinationRegistryTLSFlags(cmd *cobra.Command, v *viper.Viper, opts *registryTLSFiles) {
	fs := cmd.Flags()
	fs.StringVar(&opts.caFile, "destination-tls-ca", v.GetString(VPkgDestinationTLSCA),
		"Path to a PEM-encoded CA bundle for the destination Zarf package registry")
	fs.StringVar(&opts.certFile, "destination-tls-cert", v.GetString(VPkgDestinationTLSCert),
		"Path to a PEM-encoded client certificate chain for the destination Zarf package registry")
	fs.StringVar(&opts.keyFile, "destination-tls-key", v.GetString(VPkgDestinationTLSKey),
		"Path to a PEM-encoded client private key for the destination Zarf package registry")
	cmd.MarkFlagsRequiredTogether("destination-tls-cert", "destination-tls-key")
}
