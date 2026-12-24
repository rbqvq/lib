package minecraft

import (
	"github.com/google/uuid"
	"gitlab.com/CoiaPrant/lib/unsafe"
	"gitlab.com/go-extension/bytes"
)

type LoginStart struct {
	UserName   string
	Expiration int64
	PublicKey  []byte
	Signature  []byte
	UUID       uuid.UUID
}

func readSignatureData(r *bytes.Reader) (int64, []byte, []byte, error) {
	b, err := r.ReadByte()
	if err != nil {
		return 0, nil, nil, err
	}

	hasSignatureData, err := boolean(b)
	if err != nil {
		return 0, nil, nil, err
	}

	if !hasSignatureData {
		return 0, nil, nil, nil
	}

	// Expiration
	v, err := readFull(r, 8)
	if err != nil {
		return 0, nil, nil, err
	}
	expiration := long(v)

	// PublicKey Length
	n, err := readVarInt(r)
	if err != nil {
		return 0, nil, nil, err
	}

	// PublicKey
	v, err = readFull(r, int(n))
	if err != nil {
		return 0, nil, nil, err
	}
	publicKey := v

	// Signature Length
	n, err = readVarInt(r)
	if err != nil {
		return 0, nil, nil, err
	}

	// Signature
	v, err = readFull(r, int(n))
	if err != nil {
		return 0, nil, nil, err
	}
	signature := v
	return expiration, publicKey, signature, nil
}

func readUUID(r *bytes.Reader) (uuid.UUID, error) {
	v, err := readFull(r, 16)
	if err != nil {
		return uuid.UUID{}, err
	}

	return uuid.UUID(v), nil
}

func readOptionalUUID(r *bytes.Reader) (uuid.UUID, error) {
	v, err := r.ReadByte()
	if err != nil {
		return uuid.UUID{}, err
	}
	hasUUID, err := boolean(v)
	if err != nil {
		return uuid.UUID{}, err
	}

	if !hasUUID {
		return uuid.UUID{}, nil
	}

	return readUUID(r)
}

func parseLoginStart(version uint32, r *bytes.Reader) (*LoginStart, error) {
	n, err := readVarInt(r)
	if err != nil {
		return nil, err
	}
	v, err := readFull(r, int(n))
	if err != nil {
		return nil, err
	}
	userName := unsafe.DataString(v)

	// References:
	// * https://github.com/MCCTeam/Minecraft-Console-Client/blob/f785f509f228bf787c237ac139e6f666a960819a/MinecraftClient/Protocol/Handlers/Protocol18.cs#L2831-L2853
	// * https://minecraft.wiki/w/Minecraft_Wiki:Projects/wiki.vg_merge/Protocol?oldid=2772944#Login_Start
	switch {
	case version >= 764:
		// Minecraft 1.20.2
		uuid, err := readUUID(r)
		if err != nil {
			return nil, err
		}

		return &LoginStart{
			UserName: userName,
			UUID:     uuid,
		}, nil
	case version >= 761:
		// Minecraft 1.19.3
		//
		// The UUID is optional from 1.19.2 (760) to 1.20.1 (763).
		uuid, err := readOptionalUUID(r)
		if err != nil {
			return nil, err
		}

		return &LoginStart{
			UserName: userName,
			UUID:     uuid,
		}, nil
	case version >= 760:
		// Minecraft 1.19.2
		//
		// The signature data is optional from 1.19 (759) to 1.19.2 (760).
		// The UUID is optional from 1.19.2 (760) to 1.20.1 (763).
		expiration, publicKey, signature, err := readSignatureData(r)
		if err != nil {
			return nil, err
		}

		uuid, err := readOptionalUUID(r)
		if err != nil {
			return nil, err
		}

		return &LoginStart{
			UserName:   userName,
			Expiration: expiration,
			PublicKey:  publicKey,
			Signature:  signature,
			UUID:       uuid,
		}, nil
	case version >= 759:
		// Minecraft 1.19
		//
		// The signature data is optional from 1.19 (759) to 1.19.2 (760).
		expiration, publicKey, signature, err := readSignatureData(r)
		if err != nil {
			return nil, err
		}

		return &LoginStart{
			UserName:   userName,
			Expiration: expiration,
			PublicKey:  publicKey,
			Signature:  signature,
		}, nil
	default:
		// Before Minecraft 1.19.2 (760), the UUID is not present
		return &LoginStart{
			UserName: userName,
		}, nil
	}
}

func (m *LoginStart) hasSignatureData() bool {
	if m.Expiration != 0 {
		return true
	}
	if m.PublicKey != nil {
		return true
	}
	if m.Signature != nil {
		return true
	}
	return false
}

func (m *LoginStart) hasUUID() bool {
	return m.UUID != (uuid.UUID{})
}

func (m *LoginStart) Format(version uint32) ([]byte, error) {
	hasUUID := m.hasUUID()
	hasSignatureData := m.hasSignatureData()

	id := formatVarInt(0)
	userNameLength := formatVarInt(uint32(len(m.UserName)))

	size := len(id)
	size += len(userNameLength)
	size += len(m.UserName)

	var publicKeyLength, signatureLength []byte
	switch {
	case version >= 764:
		// Minecraft 1.20.2
		size += 16
	case version >= 761:
		// Minecraft 1.19.3
		size += 1 // hasUUID
		if m.UUID != (uuid.UUID{}) {
			size += 16
		}
	case version >= 760:
		// Minecraft 1.19.2
		size += 1 // hasSignatureData
		if hasSignatureData {
			publicKeyLength = formatVarInt(uint32(len(m.PublicKey)))
			signatureLength = formatVarInt(uint32(len(m.Signature)))

			size += 8 // expiration
			size += len(publicKeyLength)
			size += len(m.PublicKey)
			size += len(signatureLength)
			size += len(m.Signature)
		}
		size += 1 // hasUUID
		if hasUUID {
			size += 16
		}
	case version >= 759:
		// Minecraft 1.19
		size += 1 // hasSignatureData
		if hasSignatureData {
			publicKeyLength = formatVarInt(uint32(len(m.PublicKey)))
			signatureLength = formatVarInt(uint32(len(m.Signature)))

			size += 8 // expiration
			size += len(publicKeyLength)
			size += len(m.PublicKey)
			size += len(signatureLength)
			size += len(m.Signature)
		}
	}

	w := bytes.NewBuffer(make([]byte, 0, size))
	w.Write(id)
	w.Write(userNameLength)
	w.WriteString(m.UserName)
	switch {
	case version >= 764:
		// Minecraft 1.20.2
		w.Write(m.UUID[:])
	case version >= 761:
		// Minecraft 1.19.3
		writeBoolean(w, hasUUID)
		if hasUUID {
			w.Write(m.UUID[:])
		}
	case version >= 760:
		// Minecraft 1.19.2
		writeBoolean(w, hasSignatureData)
		if hasSignatureData {
			writeLong(w, m.Expiration)
			w.Write(publicKeyLength)
			w.Write(m.PublicKey)
			w.Write(signatureLength)
			w.Write(m.Signature)
		}
		writeBoolean(w, hasUUID)
		if hasUUID {
			w.Write(m.UUID[:])
		}
	case version >= 759:
		// Minecraft 1.19
		writeBoolean(w, hasSignatureData)
		if hasSignatureData {
			writeLong(w, m.Expiration)
			w.Write(publicKeyLength)
			w.Write(m.PublicKey)
			w.Write(signatureLength)
			w.Write(m.Signature)
		}
	}
	return w.Bytes(), nil
}
