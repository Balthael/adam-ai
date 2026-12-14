package native

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/gentleman-programming/gentle-ai/v5/internal/system"
)

const (
	CurlDigest  = "b618fe7feb3283395f79f4ca97eebd921295d88285aa7de9eac54beaca4e7bb9"
	CurlVersion = "8.18.0"
	systemCurl  = "/usr/bin/curl"
)

func (o Observation) classify(platform, digest string, inLab bool) Observation {
	o.Available = false
	switch {
	case o.Pending || !o.Detected || digest == "":
		o.Compatibility = "not verified"
	case platform != "linux/amd64/ubuntu" || digest != CurlDigest:
		o.Compatibility = "not compatible"
	default:
		o.Compatibility = "compatible"
		o.Available = inLab
	}
	return o
}

func (o Observation) Status() string {
	presence := "detected"
	if !o.Detected {
		presence = "not installed in PATH"
	}
	switch {
	case o.Pending:
		return presence + "; Adapter pending; compatibility not verified"
	case o.Available:
		return presence + "; compatible; available for controlled execution (approval required)"
	case o.Compatibility == "compatible":
		return presence + "; compatible; isolated lab required"
	default:
		return presence + "; " + o.Compatibility
	}
}

// InspectCurl only reads a fixed system file. The returned descriptor, not
// the displayed state, is used by the isolated adapter. No process is run.
func InspectCurl(inLab bool) (*os.File, Observation, error) {
	o := Observation{Capability: Catalog()[0], Compatibility: "not verified"}
	st, err := os.Lstat(systemCurl)
	if err != nil {
		return nil, o, err
	}
	o.Detected = true
	if !st.Mode().IsRegular() || st.Mode()&0022 != 0 || st.Mode()&0111 == 0 || st.Size() > 16<<20 {
		return nil, o, errors.New("unverified system curl")
	}
	f, err := os.Open(systemCurl)
	if err != nil {
		return nil, o, err
	}
	current, err := f.Stat()
	if err != nil || !os.SameFile(current, st) {
		f.Close()
		return nil, o, errors.New("curl changed during inspection")
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, (16<<20)+1))
	if err != nil || n != st.Size() {
		f.Close()
		return nil, o, errors.New("incomplete curl identity check")
	}
	p := system.PassivePlatformIdentity()
	o = o.classify(p.OS+"/"+p.Arch+"/"+p.Distribution, fmt.Sprintf("%x", h.Sum(nil)), inLab)
	if o.Compatibility != "compatible" {
		f.Close()
		return nil, o, errors.New("not compatible with the qualified fixture profile")
	}
	return f, o, nil
}
