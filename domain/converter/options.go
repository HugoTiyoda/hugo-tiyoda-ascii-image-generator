package converter

const (
	CharSetStandard = " .,-~:;=!*#$@"
	CharSetSimple   = " .:#@"
	CharSetDetailed = " .'`^\",:;Il!i><~+_-?][}{1)(|/tfjrxnuvczXYUJCLQ0OZmwqpdbkhao*#MW&8%B@$"
	CharSetBlocks   = " ░▒▓█"
	CharSetBraille  = "⠀⠁⠂⠃⠄⠅⠆⠇⡀⡁⡂⡃⡄⡅⡆⡇⣀⣁⣂⣃⣄⣅⣆⣇"
)

type ConversionOptions struct {
	Width   int
	CharSet string
}

func GetCharSet(name string) string {
	switch name {
	case "standard":
		return CharSetStandard
	case "simple":
		return CharSetSimple
	case "detailed":
		return CharSetDetailed
	case "blocks":
		return CharSetBlocks
	case "braille":
		return CharSetBraille
	default:
		return CharSetStandard
	}
}
