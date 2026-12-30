package svg

import "context"

func (i *iconAssets) web(ctx context.Context, raw string) error {
	i.files["assets/logo.svg"] = []byte(raw)
	if err := i.png("assets/logo.png", 256); err != nil {
		return err
	}
	if err := i.png("assets/favicon.png", 64); err != nil {
		return err
	}
	return i.ico(ctx, "assets/favicon.ico", "128,64,32")
}
