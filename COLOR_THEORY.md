# Perceived Brightness — short explanation

A concise README explaining *perceived brightness* and practical notes for converting images to ASCII art.

## What is "Perceived Brightness"?

Perceived brightness (or luminance) is a single numeric estimate of how bright a pixel appears to the human eye. It is not the simple average of R/G/B channels because human vision is more sensitive to green, less to blue, and intermediate to red. A weighted sum of the channels approximates how bright we perceive a color.

## Common formula

A widely used linear approximation (from standards like Rec.601) is:

```
L = 0.299 * R + 0.587 * G + 0.114 * B
```

Where R, G and B are in the 0–255 range. These coefficients weight green highest because the eye is most sensitive to green.

## Why this works (short)

* The human photopic response (cone sensitivity) varies by wavelength; green contributes most to perceived lightness.
* The coefficients above are a linear approximation that matches the eye’s response for many images and is cheap to compute.

## Important caveats

1. **Color encoding / gamma (sRGB):** Most images are encoded in sRGB, which is not linear. The above formula assumes linear RGB values (proportional to light energy). For higher accuracy you should:

   * convert sRGB → linear RGB (linearize),
   * compute luminance using linear values (Rec.709 or Rec.601 coefficients),
   * optionally gamma-correct or map to 0–255 afterward.

   For ASCII art, the difference may be subtle and the simple formula is usually acceptable.

2. **RGBA / transparency:** `color.RGBA()` in many libraries returns premultiplied or 16-bit values. If an image has transparency, composite the pixel over a chosen background color before computing brightness.

3. **Image sampling & aspect ratio:** A single character in a monospace font is usually taller than it is wide. To keep aspect ratio correct:

   * resize the image accounting for character aspect ratio, or
   * sample/average blocks of pixels per output character (pooling).

## Mapping brightness to ASCII

* Normalize luminance (0–255) to an index in your charset string.
* Example mapping index calculation:

```
index = int((brightness / 255.0) * float64(len(charset)-1))
```

* Many charsets are ordered from darkest (`'@'`, `'#'`) to lightest (`' '`), but check and invert if your output appears reversed.

## Quick numeric example

Pixel: R=200, G=150, B=100

```
L = 0.299*200 + 0.587*150 + 0.114*100 = 59.8 + 88.05 + 11.4 = 159.25
```

This value (≈159) is used to pick a character from the charset.

## Practical suggestions (summary)
y   
* **If you want simplicity:** use the 0.299/0.587/0.114 formula on 8-bit channels; it usually looks good for ASCII art.
* **If you want perceptual accuracy:** linearize sRGB and use Rec.709 coefficients (0.2126, 0.7152, 0.0722) on linear values.
* **Handle alpha:** composite transparent pixels onto a background first.
* **Respect aspect ratio:** either resize with an aspect correction factor or sample pixel blocks per character.
* **Consider gamma / contrast:** apply a simple gamma or contrast curve to tweak tonal response (makes ASCII denser or lighter).
* **Charset design:** test different charsets (length and order). Longer charsets give smoother gradients but may reduce contrast.

## Go-specific implementation notes

* `color.Color`'s `RGBA()` returns values in 0..65535. To get 0..255 do `v8 := uint8(v >> 8)`.
* If you ignore alpha, transparent pixels may look wrong; composite with a chosen background first.

### Example Go snippets (short)

Linearizing sRGB (pseudo-Go):

```go
func sRGBToLinear(c uint8) float64 {
    v := float64(c) / 255.0
    if v <= 0.04045 {
        return v / 12.92
    }
    return math.Pow((v+0.055)/1.055, 2.4)
}
```

Calculate luminance from 8-bit linear channels (Rec.709):

```go
L := 0.2126*R_lin + 0.7152*G_lin + 0.0722*B_lin
// map L (0..1) back to 0..255: brightness := L * 255
```
