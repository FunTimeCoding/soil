package debian

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"io"
	"strconv"
	"strings"
)

func controlMember(r io.Reader) (string, []byte) {
	magic := make([]byte, len(constant.DebianArchiveMagic))
	_, e := io.ReadFull(r, magic)
	errors.PanicOnError(e)

	if string(magic) != constant.DebianArchiveMagic {
		panic("not a Debian package: missing archive magic")
	}

	header := make([]byte, constant.DebianArchiveHeaderLength)

	for {
		if _, f := io.ReadFull(r, header); f != nil {
			panic(fmt.Sprintf("no control member: %v", f))
		}

		name := strings.TrimRight(
			strings.TrimSpace(
				string(header[:constant.DebianArchiveNameLength]),
			),
			"/",
		)
		size, g := strconv.Atoi(
			strings.TrimSpace(
				string(
					header[constant.DebianArchiveSizeOffset : constant.DebianArchiveSizeOffset+constant.DebianArchiveSizeLength],
				),
			),
		)
		errors.PanicOnError(g)
		content := make([]byte, size)
		_, h := io.ReadFull(r, content)
		errors.PanicOnError(h)

		if size%2 == 1 {
			_, i := io.ReadFull(r, make([]byte, 1))
			errors.PanicOnError(i)
		}

		if strings.HasPrefix(name, constant.DebianControlMemberPrefix) {
			return name, content
		}
	}
}
