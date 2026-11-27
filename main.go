package main

import (
	"context"
	"fmt"
	"image"
	"os"

	"github.com/hymkor/go-image2ansi"
	"rsc.io/qr"
)

func mains(args []string) error {
	ctx := context.Background()
	pen := image2ansi.MonoChrome
	for i, s := range args {
		if i > 0 {
			os.Stdout.Write([]byte{'\n'})
		}
		code, err := qr.Encode(s, qr.L)
		if err != nil {
			return err
		}
		img := code.Image()
		d := code.Size + 1
		rec := image.Rect(0, 0, d, d)
		err = pen.Draw(ctx, img, rec, os.Stdout)
		if err != nil {
			return fmt.Errorf("%w: %s", err, s)
		}
	}
	return nil
}

func main() {
	if err := mains(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
