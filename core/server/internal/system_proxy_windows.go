//go:build windows

package internal

import (
	"context"
	"fmt"
	"syscall"
	"unsafe"

	"github.com/sagernet/sing-box/common/settings"
	"github.com/sagernet/sing/common/metadata"
	"golang.org/x/sys/windows"
)

const (
	internetOptionPerConnectionOption  = 75
	internetOptionSettingsChanged      = 39
	internetOptionProxySettingsChanged = 95
	internetOptionRefresh              = 37

	internetPerConnFlags              = 1
	internetPerConnProxyServer        = 2
	internetPerConnProxyBypass        = 3
	internetPerConnAutoconfigURL      = 4
	internetPerConnAutodiscoveryFlags = 5

	proxyTypeDirect = 1
	proxyTypeProxy  = 2
)

var (
	wininetModule              = windows.NewLazySystemDLL("wininet.dll")
	internetSetOptionProcedure = wininetModule.NewProc("InternetSetOptionW")
)

type internetPerConnOptionList struct {
	Size        uint32
	Connection  uintptr
	OptionCount uint32
	OptionError uint32
	Options     uintptr
}

type internetPerConnOption struct {
	Option uint32
	Value  [8]byte
}

func setInternetOption(option uintptr, buffer uintptr, size uint32) error {
	result, _, callErr := syscall.SyscallN(
		internetSetOptionProcedure.Addr(),
		0,
		option,
		buffer,
		uintptr(size),
	)
	if result == 1 {
		return nil
	}
	if callErr != syscall.Errno(0) {
		return callErr
	}
	return fmt.Errorf("InternetSetOptionW failed")
}

func setWinINetOptions(options []internetPerConnOption) error {
	list := internetPerConnOptionList{
		Size:        uint32(unsafe.Sizeof(internetPerConnOptionList{})),
		OptionCount: uint32(len(options)),
		Options:     uintptr(unsafe.Pointer(&options[0])),
	}
	if err := setInternetOption(internetOptionPerConnectionOption, uintptr(unsafe.Pointer(&list)), list.Size); err != nil {
		return err
	}
	if err := setInternetOption(internetOptionSettingsChanged, 0, 0); err != nil {
		return err
	}
	if err := setInternetOption(internetOptionProxySettingsChanged, 0, 0); err != nil {
		return err
	}
	return setInternetOption(internetOptionRefresh, 0, 0)
}

func uint32Option(option uint32, value uint32) internetPerConnOption {
	var result internetPerConnOption
	result.Option = option
	*(*uint32)(unsafe.Pointer(&result.Value[0])) = value
	return result
}

func pointerOption(option uint32, value string) internetPerConnOption {
	var result internetPerConnOption
	result.Option = option
	utf16, _ := windows.UTF16FromString(value)
	*(*uintptr)(unsafe.Pointer(&result.Value[0])) = uintptr(unsafe.Pointer(&utf16[0]))
	return result
}

type windowsSystemProxy struct {
	serverAddr metadata.Socksaddr
	enabled    bool
}

func newSystemProxy(_ context.Context, serverAddr metadata.Socksaddr, _ bool, bypassDomain []string) (settings.SystemProxy, error) {
	_ = bypassDomain
	return &windowsSystemProxy{serverAddr: serverAddr}, nil
}

func (p *windowsSystemProxy) IsEnabled() bool {
	return p.enabled
}

func (p *windowsSystemProxy) Enable() error {
	proxy := "http://" + p.serverAddr.String()
	options := []internetPerConnOption{
		uint32Option(internetPerConnFlags, proxyTypeDirect|proxyTypeProxy),
		pointerOption(internetPerConnProxyServer, proxy),
		pointerOption(internetPerConnProxyBypass, ""),
		pointerOption(internetPerConnAutoconfigURL, ""),
		uint32Option(internetPerConnAutodiscoveryFlags, 0),
	}
	if err := setWinINetOptions(options); err != nil {
		return err
	}
	p.enabled = true
	return nil
}

func (p *windowsSystemProxy) Disable() error {
	options := []internetPerConnOption{
		uint32Option(internetPerConnFlags, proxyTypeDirect),
		pointerOption(internetPerConnProxyServer, ""),
		pointerOption(internetPerConnProxyBypass, ""),
		pointerOption(internetPerConnAutoconfigURL, ""),
		uint32Option(internetPerConnAutodiscoveryFlags, 0),
	}
	if err := setWinINetOptions(options); err != nil {
		return err
	}
	p.enabled = false
	return nil
}

func (p *windowsSystemProxy) Close() error {
	return p.Disable()
}
