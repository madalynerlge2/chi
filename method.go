package chi

import (
	"strings"
)

// methodTyp is a bitfield of supported HTTP methods.
type methodTyp uint

const (
	mCONNECT methodTyp = 1 << iota
	mDELETE
	mGET
	mHEAD
	mOPTIONS
	mPATCH
	mPOST
	mPUT
	mTRACE
	mALL    = mCONNECT | mDELETE | mGET | mHEAD | mOPTIONS | mPATCH | mPOST | mPUT | mTRACE
	mSTUB   = 1 << 15
	mSTUBOR = mSTUB | mALL
)

var methodMap = map[string]methodTyp{
	"CONNECT": mCONNECT,
	"DELETE":  mDELETE,
	"GET":     mGET,
	"HEAD":    mHEAD,
	"OPTIONS": mOPTIONS,
	"PATCH":   mPATCH,
	"POST":    mPOST,
	"PUT":     mPUT,
	"TRACE":   mTRACE,
}

// RegisterMethod adds support for custom HTTP method handlers, available via
// Router#Method and Router#MethodFunc.
func RegisterMethod(method string) {
	method = strings.ToUpper(method)
	if method == "" {
		return
	}
	if _, ok := methodMap[method]; ok {
		return
	}
	// Find the next available bit position
	nextBit := methodTyp(1) << uint(len(methodMap))
	methodMap[method] = nextBit
}