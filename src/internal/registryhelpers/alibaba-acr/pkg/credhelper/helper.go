// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Zarf Authors

// Package credhelper supplies the Alibaba registry helper API used by Cosign.
package credhelper

import (
	"io"

	"github.com/docker/docker-credential-helpers/credentials"
)

type ACRHelper struct{}

func NewACRHelper() *ACRHelper { return &ACRHelper{} }

func (h *ACRHelper) WithLoggerOut(io.Writer) *ACRHelper { return h }

func (*ACRHelper) Get(string) (string, string, error) {
	return "", "", credentials.NewErrCredentialsNotFound()
}
