// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Zarf Authors

// Package ecr supplies the Amazon ECR helper API used by Cosign.
package ecr

import (
	"io"

	"github.com/docker/docker-credential-helpers/credentials"
)

type ECRHelper struct{}
type Option func(*ECRHelper)

func WithLogger(io.Writer) Option { return func(*ECRHelper) {} }

func NewECRHelper(opts ...Option) *ECRHelper {
	helper := &ECRHelper{}
	for _, opt := range opts {
		opt(helper)
	}
	return helper
}

func (*ECRHelper) Get(string) (string, string, error) {
	return "", "", credentials.NewErrCredentialsNotFound()
}
