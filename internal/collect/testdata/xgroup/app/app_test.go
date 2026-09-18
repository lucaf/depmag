package app

import (
	"testing"

	"golang.org/x/sync/errgroup"
)

func TestF(t *testing.T) { errgroup.F(); F() }
