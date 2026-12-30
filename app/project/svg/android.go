package svg

func (i *iconAssets) android() error {
	for density, size := range map[string]uint{"mdpi": 48, "hdpi": 72, "xhdpi": 96, "xxhdpi": 144, "xxxhdpi": 192} {
		if err := i.png("tools/android/app/src/main/res/mipmap-"+density+"/ic_launcher.png", size); err != nil {
			return err
		}
	}
	return nil
}
