//go:build windows

package internal

import (
	"context"
	"fmt"
	"runtime"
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
	Value  uintptr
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
	defer runtime.KeepAlive(options)
	defer runtime.KeepAlive(&list)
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
	return internetPerConnOption{Option: option, Value: uintptr(value)}
}

func pointerOption(option uint32, value *uint16) internetPerConnOption {
	return internetPerConnOption{Option: option, Value: uintptr(unsafe.Pointer(value))}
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
	proxyValue, err := windows.UTF16PtrFromString(proxy)
	if err != nil {
		return fmt.Errorf("encode system proxy address: %w", err)
	}
	emptyValue, err := windows.UTF16PtrFromString("")
	if err != nil {
		return fmt.Errorf("encode empty system proxy option: %w", err)
	}
	options := []internetPerConnOption{
		uint32Option(internetPerConnFlags, proxyTypeDirect|proxyTypeProxy),
		pointerOption(internetPerConnProxyServer, proxyValue),
		pointerOption(internetPerConnProxyBypass, emptyValue),
		pointerOption(internetPerConnAutoconfigURL, emptyValue),
		uint32Option(internetPerConnAutodiscoveryFlags, 0),
	}
	err = setWinINetOptions(options)
	runtime.KeepAlive(proxyValue)
	runtime.KeepAlive(emptyValue)
	if err != nil {
		return err
	}
	p.enabled = true
	return nil
}

func (p *windowsSystemProxy) Disable() error {
	emptyValue, err := windows.UTF16PtrFromString("")
	if err != nil {
		return fmt.Errorf("encode empty system proxy option: %w", err)
	}
	options := []internetPerConnOption{
		uint32Option(internetPerConnFlags, proxyTypeDirect),
		pointerOption(internetPerConnProxyServer, emptyValue),
		pointerOption(internetPerConnProxyBypass, emptyValue),
		pointerOption(internetPerConnAutoconfigURL, emptyValue),
		uint32Option(internetPerConnAutodiscoveryFlags, 0),
	}
	err = setWinINetOptions(options)
	runtime.KeepAlive(emptyValue)
	if err != nil {
		return err
	}
	p.enabled = false
	return nil
}

func (p *windowsSystemProxy) Close() error {
	return p.Disable()
}
