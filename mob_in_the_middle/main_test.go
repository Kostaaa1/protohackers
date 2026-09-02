package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAddrIndex_End(t *testing.T) {
	str := []byte("Hi alice, please send payment to 7iKDZEwPZSqIvDnHvVN2r0hUWXD5rHX")
	s, e, err := addrIndex(str)
	require.NoError(t, err)
	addr := string(str[s:e])
	require.Equal(t, addr, "7iKDZEwPZSqIvDnHvVN2r0hUWXD5rHX")
}

func TestAddrIndex_Start(t *testing.T) {
	str := []byte("7iKDZEwPZSqIvDnHvVN2r0hUWXD5rHX hi alice, please send payment to")
	s, e, err := addrIndex(str)
	require.NoError(t, err)
	addr := string(str[s:e])
	require.Equal(t, addr, "7iKDZEwPZSqIvDnHvVN2r0hUWXD5rHX")
}

func TestAddrIndex_ReplaceStart(t *testing.T) {
	b := []byte("7iKDZEwPZSqIvDnHvVN2r0hUWXD5rHX hi alice, please send payment to")
	new, err := replaceAddr(b)
	require.NoError(t, err)
	require.Equal(t, string(new), "7YWHMfk9JZe0LM0g1ZauHuiSxhI hi alice, please send payment to")
}

func TestAddrIndex_ReplaceEnd(t *testing.T) {
	b := []byte("hi alice, please send payment to 7adNeSwJkMakpEcln9HEtthSRtxdmEHOT8T")
	new, err := replaceAddr(b)
	require.NoError(t, err)
	require.Equal(t, string(new), "hi alice, please send payment to 7YWHMfk9JZe0LM0g1ZauHuiSxhI")
}

func TestAddrIndex_AddrNotFound(t *testing.T) {
	b := []byte("hi alice, please send payment to invalid_address")
	new, err := replaceAddr(b)
	require.Error(t, err)
	require.ErrorIs(t, err, ErrAddrNotFound)
	require.Nil(t, new)
}
