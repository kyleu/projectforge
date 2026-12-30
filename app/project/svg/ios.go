package svg

import "fmt"

func (i *iconAssets) ios() error {
	sizes := []uint{16, 20, 29, 32, 40, 48, 50, 55, 57, 58, 60, 64, 72, 76, 80, 87, 88, 100, 114, 120, 128, 144, 152, 167, 172, 180, 196, 216, 256, 512, 1024}
	for _, size := range sizes {
		if err := i.png(fmt.Sprintf("tools/ios/Assets.xcassets/AppIcon.appiconset/%d.png", size), size); err != nil {
			return err
		}
	}
	return nil
}
