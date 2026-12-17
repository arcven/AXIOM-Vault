package safeio

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf16"
	"unsafe"

	w "golang.org/x/sys/windows"
)

var absent = errors.New("name unused")
var volumeName = regexp.MustCompile(`^\\Device\\HarddiskVolume[0-9]+$`)

func closeHandle(h w.Handle) error {
	if w.CloseHandle(h) != nil {
		return ErrClose
	}
	return nil
}

// Open one component at a time. Never chase a reparse point or reopen by name.
func ntOpen(parent w.Handle, name string, rights, share, disposition, options uint32, sd *w.SECURITY_DESCRIPTOR) (w.Handle, error) {
	s, err := w.NewNTUnicodeString(name)
	if err != nil {
		return 0, ErrPath
	}
	oa := w.OBJECT_ATTRIBUTES{RootDirectory: parent, ObjectName: s, Attributes: w.OBJ_CASE_INSENSITIVE | w.OBJ_DONT_REPARSE, SecurityDescriptor: sd}
	oa.Length = uint32(unsafe.Sizeof(oa))
	var h w.Handle
	var ios w.IO_STATUS_BLOCK
	err = w.NtCreateFile(&h, rights|w.SYNCHRONIZE|w.FILE_READ_ATTRIBUTES, &oa, &ios, nil, w.FILE_ATTRIBUTE_NORMAL, share, disposition, options|w.FILE_OPEN_REPARSE_POINT|w.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
	if errors.Is(err, w.STATUS_OBJECT_NAME_NOT_FOUND) {
		return 0, absent
	}
	if err != nil {
		return 0, ErrAccess
	}
	return h, nil
}

func normal(h w.Handle, dir bool) bool {
	var data w.ByHandleFileInformation
	if w.GetFileInformationByHandle(h, &data) != nil {
		return false
	}
	const forbidden = w.FILE_ATTRIBUTE_REPARSE_POINT | w.FILE_ATTRIBUTE_DEVICE | w.FILE_ATTRIBUTE_OFFLINE
	return data.FileAttributes&forbidden == 0 && (data.FileAttributes&w.FILE_ATTRIBUTE_DIRECTORY != 0) == dir && (dir || data.NumberOfLinks == 1)
}

func ownerOK(h w.Handle, private bool) bool {
	token, err := w.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return false
	}
	sd, err := w.GetSecurityInfo(h, w.SE_FILE_OBJECT, w.OWNER_SECURITY_INFORMATION|w.DACL_SECURITY_INFORMATION)
	if err != nil {
		return false
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil || !owner.Equals(token.User.Sid) {
		return false
	}
	if !private {
		return true
	}
	control, _, err := sd.Control()
	if err != nil || control&w.SE_DACL_PROTECTED == 0 {
		return false
	}
	dacl, _, err := sd.DACL()
	if err != nil || dacl == nil || dacl.AceCount != 1 {
		return false
	}
	var ace *w.ACCESS_ALLOWED_ACE
	if w.GetAce(dacl, 0, &ace) != nil || ace == nil {
		return false
	}
	// Require exactly one non-inherited full control ACE for the effective user.
	return ace.Header.AceType == w.ACCESS_ALLOWED_ACE_TYPE && ace.Header.AceFlags == 0 && ace.Mask == 0x1f01ff && (*w.SID)(unsafe.Pointer(&ace.SidStart)).Equals(owner)
}

func privateSD() (*w.SECURITY_DESCRIPTOR, error) {
	u, err := w.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, ErrAccess
	}
	sid := u.User.Sid.String()
	sd, err := w.SecurityDescriptorFromString("O:" + sid + "D:P(A;;FA;;;" + sid + ")")
	if err != nil {
		return nil, ErrAccess
	}
	return sd, nil
}

type directory struct {
	handles []w.Handle
	leaf    string
}

func (d *directory) last() w.Handle { return d.handles[len(d.handles)-1] }
func (d *directory) close() error {
	var err error
	for i := len(d.handles) - 1; i >= 0; i-- {
		err = errors.Join(err, closeHandle(d.handles[i]))
	}
	d.handles = nil
	return err
}

var reserved = regexp.MustCompile("(?i)^(CON|PRN|AUX|NUL|CLOCK[$]|CONIN[$]|CONOUT[$]|COM[0-9¹²³]|LPT[0-9¹²³]) *([.]|$)")

func validComponent(name string) bool {
	if reserved.MatchString(name) {
		return false
	}
	return name != "" && filepath.IsLocal(name) && name != "." && name != ".." && !strings.HasSuffix(name, ".") && !strings.HasSuffix(name, " ") &&
		!strings.ContainsAny(name, `<>:"/\\|?*`) && strings.IndexFunc(name, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) < 0 && len(utf16.Encode([]rune(name))) <= 255
}

func parent(path string) (*directory, error) {
	// Refuse network/device syntax and parent traversal before consulting the OS.
	path = filepath.FromSlash(path)
	if path == "" || strings.HasPrefix(path, "\\") || strings.HasSuffix(path, "\\") || (!filepath.IsAbs(path) && filepath.VolumeName(path) != "") {
		return nil, ErrPath
	}
	for _, part := range strings.Split(strings.TrimPrefix(path, filepath.VolumeName(path)), "\\") {
		if part != "" && part != "." && !validComponent(part) {
			return nil, ErrPath
		}
	}
	full, err := filepath.Abs(path)
	if err != nil || len(full) < 5 || len(filepath.VolumeName(full)) != 2 || full[1:3] != ":\\" {
		return nil, ErrPath
	}
	parts := strings.Split(full[3:], "\\")
	if len(parts) < 2 || len(parts) > 128 {
		return nil, ErrPath
	}
	for _, part := range parts {
		if !validComponent(part) {
			return nil, ErrPath
		}
	}
	drive, err := w.UTF16PtrFromString(full[:2])
	if err != nil {
		return nil, ErrPath
	}
	var buf [512]uint16
	if _, err = w.QueryDosDevice(drive, &buf[0], uint32(len(buf))); err != nil {
		return nil, ErrPath
	}
	vol := w.UTF16ToString(buf[:])
	if !volumeName.MatchString(vol) {
		return nil, ErrPath
	}
	const share = w.FILE_SHARE_READ | w.FILE_SHARE_WRITE
	root, err := ntOpen(0, vol+"\\", w.FILE_TRAVERSE, share|w.FILE_SHARE_DELETE, w.FILE_OPEN, w.FILE_DIRECTORY_FILE, nil)
	if err != nil {
		return nil, err
	}
	d := &directory{[]w.Handle{root}, parts[len(parts)-1]}
	fail := func() (*directory, error) { return nil, errors.Join(ErrPath, d.close()) }
	var fs [32]uint16
	if w.GetVolumeInformationByHandle(root, nil, 0, nil, nil, nil, &fs[0], uint32(len(fs))) != nil || w.UTF16ToString(fs[:]) != "NTFS" || !normal(root, true) {
		return fail()
	}
	for i, name := range parts[:len(parts)-1] {
		rights := uint32(w.FILE_TRAVERSE)
		if i == len(parts)-2 {
			rights |= w.READ_CONTROL
		}
		h, err := ntOpen(d.last(), name, rights, share, w.FILE_OPEN, w.FILE_DIRECTORY_FILE, nil)
		if err != nil {
			return fail()
		}
		d.handles = append(d.handles, h)
		if !normal(h, true) {
			return fail()
		}
	}
	if !ownerOK(d.last(), false) {
		return fail()
	}
	return d, nil
}

func Open(path string, private bool) (*Input, error) {
	d, err := parent(path)
	if err != nil {
		return nil, err
	}
	h, err := ntOpen(d.last(), d.leaf, w.GENERIC_READ, w.FILE_SHARE_READ, w.FILE_OPEN, w.FILE_NON_DIRECTORY_FILE, nil)
	closed := d.close()
	if err != nil {
		return nil, errors.Join(ErrAccess, closed)
	}
	if closed != nil || !normal(h, false) || !ownerOK(h, private) {
		return nil, errors.Join(ErrAccess, closed, closeHandle(h))
	}
	return &Input{os.NewFile(uintptr(h), "input")}, nil
}

type Pending struct {
	d    *directory
	h    w.Handle
	file *os.File
}

func Stage(output string) (*Pending, error) {
	d, err := parent(output)
	if err != nil {
		return nil, err
	}
	// Early rejection avoids unnecessary work. The atomic rename still decides.
	existing, probe := ntOpen(d.last(), d.leaf, 0, w.FILE_SHARE_READ|w.FILE_SHARE_WRITE|w.FILE_SHARE_DELETE, w.FILE_OPEN, 0, nil)
	if probe == nil {
		return nil, errors.Join(ErrPublish, closeHandle(existing), d.close())
	}
	if !errors.Is(probe, absent) {
		return nil, errors.Join(ErrPublish, d.close())
	}
	sd, err := privateSD()
	if err != nil {
		return nil, errors.Join(err, d.close())
	}
	var nonce [16]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		return nil, errors.Join(ErrWrite, d.close())
	}
	name := ".axiom-" + hex.EncodeToString(nonce[:]) + ".tmp"
	h, err := ntOpen(d.last(), name, w.GENERIC_WRITE|w.READ_CONTROL|w.DELETE, 0, w.FILE_CREATE, w.FILE_NON_DIRECTORY_FILE, sd)
	if err != nil {
		return nil, errors.Join(ErrWrite, d.close())
	}
	p := &Pending{d: d, h: h}
	if !normal(h, false) || !ownerOK(h, true) {
		return nil, errors.Join(ErrAccess, p.Abort())
	}
	var writer w.Handle
	proc := w.CurrentProcess()
	if w.DuplicateHandle(proc, h, proc, &writer, 0, false, w.DUPLICATE_SAME_ACCESS) != nil {
		return nil, errors.Join(ErrWrite, p.Abort())
	}
	p.file = os.NewFile(uintptr(writer), "stage")
	return p, nil
}
func (p *Pending) Write(b []byte) (int, error) {
	if p.file == nil {
		return 0, ErrWrite
	}
	n, err := p.file.Write(b)
	if err != nil || n != len(b) {
		return n, ErrWrite
	}
	return n, nil
}
func (p *Pending) finish() error {
	h := p.h
	p.h = 0
	return errors.Join(closeHandle(h), p.d.close())
}
func (p *Pending) Abort() error {
	if p.h == 0 {
		return nil
	}
	var err error
	if p.file != nil && p.file.Close() != nil {
		err = ErrClose
	}
	p.file = nil
	// Mark only the object we created for deletion, never a path from a caller.
	var ios w.IO_STATUS_BLOCK
	flag := byte(1)
	if w.NtSetInformationFile(p.h, &ios, &flag, 1, w.FileDispositionInformation) != nil {
		err = errors.Join(err, ErrCleanup)
	}
	return errors.Join(err, p.finish())
}

func (p *Pending) Commit() error {
	if p.h == 0 || p.file == nil {
		return ErrWrite
	}
	syncErr := p.file.Sync()
	closeErr := p.file.Close()
	p.file = nil
	if syncErr != nil || closeErr != nil || !normal(p.h, false) || !ownerOK(p.h, true) {
		return errors.Join(ErrWrite, p.Abort())
	}
	// FILE_RENAME_INFORMATION. ReplaceIfExists is zero and the destination
	// is a single component relative to the already pinned directory.
	var info struct {
		Replace uint32
		Root    w.Handle
		Length  uint32
		Name    [256]uint16
	}
	info.Root = p.d.last()
	info.Length = uint32(2 * copy(info.Name[:], utf16.Encode([]rune(p.d.leaf))))
	var ios w.IO_STATUS_BLOCK
	err := w.NtSetInformationFile(p.h, &ios, (*byte)(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)), w.FileRenameInformation)
	if err != nil {
		return errors.Join(ErrPublish, p.Abort())
	}
	return p.finish()
}
