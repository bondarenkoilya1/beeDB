package bitmap

type Record []byte

func New(bits int) Record {
	return make([]byte, (bits+7)/8)
}

func IsSet(r Record, idx int) bool {
	return (r[idx/8] & (1 << (idx % 8))) != 0
}

func Clear(r Record, idx int) {
	r[idx/8] &^= 1 << (idx % 8)
}

func Set(r Record, idx int) {
	r[idx/8] |= 1 << (idx % 8)
}

func Toggle(r Record, idx int) {
	r[idx/8] ^= 1 << (idx % 8)
}
