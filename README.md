type-qr
=======

Usage
-----

```
type-qr https://github.com/hymkor/type-qr
```

![](./image.png)

Technical Details
------------------

- Text to QR code image:  
  [rsc.io/qr](https://pkg.go.dev/rsc.io/qr)
- QR code image to terminal text using `U+0020` (space), `U+2580` (upper half block), `U+2584` (lower half block), and `U+2588` (full block):  
  [hymkor/go-image2ansi](https://github.com/hymkor/go-image2ansi)
