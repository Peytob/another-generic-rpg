package prepare

const nullTerminator = "\x00"

func PrepareCString(value string) string {
	return value + nullTerminator
}
