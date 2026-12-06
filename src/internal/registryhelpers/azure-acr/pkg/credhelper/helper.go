// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Zarf Authors

// Package credhelper supplies the Azure registry helper API used by Cosign.
package credhelper

import (
	"errors"

	"github.com/docker/docker-credential-helpers/credentials"
)

type ACRCredHelper struct{}

func NewACRCredentialsHelper() credentials.Helper { return &ACRCredHelper{} }

func (ACRCredHelper) Get(string) (string, string, error) {
	return "", "", credentials.NewErrCredentialsNotFound()
}

func (ACRCredHelper) Add(*credentials.Credentials) error { return errors.ErrUnsupported }
func (ACRCredHelper) Delete(string) error                { return errors.ErrUnsupported }
func (ACRCredHelper) List() (map[string]string, error)   { return nil, errors.ErrUnsupported }
