//go:build !windows

package internal

import (
	"context"

	"github.com/sagernet/sing-box/common/settings"
	"github.com/sagernet/sing/common/metadata"
)

func newSystemProxy(ctx context.Context, serverAddr metadata.Socksaddr, supportSOCKS bool, bypassDomain []string) (settings.SystemProxy, error) {
	return settings.NewSystemProxy(ctx, serverAddr, supportSOCKS, bypassDomain)
}
