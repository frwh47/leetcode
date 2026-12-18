package p0443

type stringCompression interface {
	compress(chars []byte) int
}
