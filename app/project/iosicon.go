package project

import (
	"regexp"

	"github.com/pkg/errors"

	"projectforge.dev/projectforge/app/util"
)

const IOSIconSize = 1024

var iconColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func (i *Info) IOSBackground() string {
	return util.OrDefault(i.IOSIconBackground, "#ffffff")
}

func (i *Info) ValidateIOSIcon() error {
	if !iconColor.MatchString(i.IOSBackground()) {
		return errors.New("iOS icon background must be an opaque #RRGGBB color")
	}
	if i.IOSIconFill != "" && !iconColor.MatchString(i.IOSIconFill) {
		return errors.New("iOS icon fill must be a #RRGGBB color")
	}
	if i.IOSIconPadding < 0 || i.IOSIconPadding >= IOSIconSize/2 {
		return errors.Errorf("iOS icon padding must be between 0 and %d pixels per side", IOSIconSize/2-1)
	}
	return nil
}
