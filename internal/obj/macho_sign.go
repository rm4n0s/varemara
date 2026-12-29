package obj

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
)

// The embedded signature of an arm64 executable is one CodeDirectory in
// a SuperBlob (Apple's cs_blobs.h). Unlike the load commands, its fields
// are big endian. Apple's code signing pages are 4 KiB even on 16 KiB VM pages.
const (
	macHashPage     = 4096
	directoryOffset = 20                                // header and a single blob index
	directorySize   = 88                                // through execSegFlags in version 0x20400
	hashOffset      = directorySize + 2*sha256.Size + 1 // hexadecimal identifier and NUL
)

func macSignatureSize(end uint64) uint64 {
	return directoryOffset + hashOffset + ((end+macHashPage-1)/macHashPage)*sha256.Size
}

// signMac fills in the UUID and the signature. Derive both identifiers from
// the unsigned image with the UUID field zeroed. Hash the final UUID as part
// of page zero. The last page ends exactly where the signature starts.
func signMac(file []byte, uuid, end, textSize uint64) {
	id := sha256.Sum256(file[:end])
	copy(file[uuid:uuid+16], id[:16])
	sig := file[end:]
	put := binary.BigEndian.PutUint32
	put(sig, 0xfade0cc0) // CSMAGIC_EMBEDDED_SIGNATURE
	put(sig[4:], uint32(len(sig)))
	put(sig[8:], 1)
	put(sig[16:], directoryOffset)
	dir := sig[directoryOffset:]
	put(dir, 0xfade0c02) // CSMAGIC_CODEDIRECTORY
	put(dir[4:], uint32(len(dir)))
	put(dir[8:], 0x20400)
	put(dir[12:], 0x20002) // CS_LINKER_SIGNED | CS_ADHOC
	put(dir[16:], hashOffset)
	put(dir[20:], directorySize)
	put(dir[28:], uint32((end+macHashPage-1)/macHashPage))
	put(dir[32:], uint32(end))
	dir[36], dir[37], dir[39] = sha256.Size, 2, 12
	binary.BigEndian.PutUint64(dir[72:], textSize)
	binary.BigEndian.PutUint64(dir[80:], 1) // CS_EXECSEG_MAIN_BINARY
	hex.Encode(dir[directorySize:], id[:])
	out := dir[hashOffset:]
	for start := uint64(0); start < end; start += macHashPage {
		page := sha256.Sum256(file[start:min(start+macHashPage, end)])
		copy(out, page[:])
		out = out[sha256.Size:]
	}
}
