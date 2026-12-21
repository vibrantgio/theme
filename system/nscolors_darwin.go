package system

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit

#include <stdlib.h>

#include "nscolors_darwin.h"
*/
import "C"

import (
	"image/color"
	"reflect"
	"strings"
	"unsafe"

	"github.com/vibrantgio/theme/tokens"
)

// It starts from the recorded set, so a name this system does not carry keeps
// the recorded value rather than a zero. A field tagged `appkit:"-"` is not asked
// for: the platform gives the colour no NSColor name, or the name's answer is not
// the pixel that the platform draws.
func liveSet(dark bool) tokens.PlatformColors {
	p := tokens.PlatformLight
	if dark {
		p = tokens.PlatformDark
	}
	set := reflect.ValueOf(&p).Elem()
	typ := set.Type()
	for i := range typ.NumField() {
		if typ.Field(i).Tag.Get("appkit") == "-" {
			continue
		}
		if c, ok := nsColor(appKitName(typ.Field(i).Name), dark); ok {
			set.Field(i).Set(reflect.ValueOf(c))
		}
	}
	return p
}

// ok is false where the platform has no such name or cannot express it in sRGB.
func nsColor(name string, dark bool) (c color.NRGBA, ok bool) {
	property := C.CString(name)
	defer C.free(unsafe.Pointer(property))
	var rgba [4]C.uchar
	appearance := C.int(0)
	if dark {
		appearance = 1
	}
	if C.vgio_theme_nscolor(property, appearance, &rgba[0]) == 0 {
		return color.NRGBA{}, false
	}
	return color.NRGBA{R: uint8(rgba[0]), G: uint8(rgba[1]), B: uint8(rgba[2]), A: uint8(rgba[3])}, true
}

// A field is AppKit's name with the trailing "Color" dropped, and the system
// colours carry no such suffix.
func appKitName(field string) string {
	name := strings.ToLower(field[:1]) + field[1:]
	if strings.HasPrefix(field, "System") {
		return name
	}
	return name + "Color"
}
