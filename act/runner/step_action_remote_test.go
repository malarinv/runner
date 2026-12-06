// Copyright 2026 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: GPL-3.0-or-later

package runner

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestActionHostedOnSameInstanceAsWorkflow(t *testing.T) {
	const (
		origin    = "https://forgejo.internal.example:3000"
		canonical = "https://forge.example.com"
	)
	aliases := []string{canonical, "https://forge.example.com/"}

	tests := []struct {
		name                   string
		actionURL              string
		originInstance         string
		defaultActionsInstance string
		instanceAliases        []string
		expected               bool
	}{
		{
			name:                   "absolute action URL matches the origin",
			actionURL:              "https://forgejo.internal.example:3000",
			originInstance:         origin,
			defaultActionsInstance: canonical,
			expected:               true,
		},
		{
			name:                   "absolute action URL matches an alias",
			actionURL:              "https://forge.example.com",
			originInstance:         origin,
			defaultActionsInstance: canonical,
			instanceAliases:        aliases,
			expected:               true,
		},
		{
			name:                   "alias matches with a trailing slash",
			actionURL:              "https://forge.example.com/",
			originInstance:         origin,
			defaultActionsInstance: canonical,
			instanceAliases:        aliases,
			expected:               true,
		},
		{
			name:                   "absolute action URL matches neither origin nor alias",
			actionURL:              "https://github.com",
			originInstance:         origin,
			defaultActionsInstance: canonical,
			instanceAliases:        aliases,
			expected:               false,
		},
		{
			name:                   "relative action resolves to the default instance through an alias",
			actionURL:              "",
			originInstance:         origin,
			defaultActionsInstance: canonical,
			instanceAliases:        aliases,
			expected:               true,
		},
		{
			name:                   "relative action without aliases keeps the old behaviour",
			actionURL:              "",
			originInstance:         origin,
			defaultActionsInstance: canonical,
			expected:               false,
		},
		{
			name:                   "hostname and URL compare after scheme removal",
			actionURL:              "forge.example.com",
			originInstance:         "https://forge.example.com",
			defaultActionsInstance: canonical,
			expected:               true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, actionHostedOnSameInstanceAsWorkflow(tt.actionURL, tt.originInstance, tt.defaultActionsInstance, tt.instanceAliases))
		})
	}
}
