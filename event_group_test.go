package axiom_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
)

func TestEventGroup_String(t *testing.T) {
	for _, tc := range []struct {
		group axiom.EventGroup
		name  string
	}{
		{axiom.EventGroupRunner, "runner"},
		{axiom.EventGroupCase, "case"},
		{axiom.EventGroupStep, "step"},
		{axiom.EventGroupSetup, "setup"},
		{axiom.EventGroupTeardown, "teardown"},
		{axiom.EventGroupFixture, "fixture"},
		{axiom.EventGroupResource, "resource"},
		{axiom.EventGroupLog, "log"},
		{axiom.EventGroupAssert, "assert"},
		{axiom.EventGroupArtefact, "artefact"},
		{"", ""},
	} {
		assert.Equal(t, tc.name, tc.group.String())
	}
}
