// Copyright (c) 2026, The Garble Authors.
// See LICENSE for licensing information.

package literals

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	mathrand "math/rand"
	"reflect"

	ah "mvdan.cc/garble/internal/asthelper"
)

func (or *obfRand) sharedBlobStringCall(data string) *ast.CallExpr {
	if or.blobStringDecoder == "" {
		or.blobStringDecoder = or.nextLiftedFuncName("sharedBlobStringDecoder")
		body := sharedBlobDecodeBody()
		source := fmt.Sprintf("package p\nfunc %s(input string, low, high int) string { decode := func(input string) []byte %s; return string(decode(input)[low:high]) }", or.blobStringDecoder, body)
		parsed, err := parser.ParseFile(token.NewFileSet(), "", source, 0)
		if err != nil {
			panic(err)
		}
		clearNodePositions(parsed.Decls[0])
		or.liftedFuncs = append(or.liftedFuncs, parsed.Decls...)
	}
	junkBytes := make([]byte, or.rnd.Intn(maxStringJunkBytes-minStringJunkBytes)+minStringJunkBytes)
	or.rnd.Read(junkBytes)
	splitIdx := or.rnd.Intn(len(junkBytes))
	plain := []byte(data)
	plainWithJunk := append(append(junkBytes[:splitIdx:splitIdx], plain...), junkBytes[splitIdx:]...)
	encoded := encodeSharedBlob(or.rnd, plainWithJunk)
	return ah.CallExpr(ast.NewIdent(or.blobStringDecoder), ah.StringLit(string(encoded)), ah.IntLit(splitIdx), ah.IntLit(splitIdx+len(plain)))
}

// Parsed decoder positions belong to a temporary file set. Leave the lifted
// function positionless so non-tiny source mapping treats it as generated code.
func clearNodePositions(node ast.Node) {
	positionType := reflect.TypeFor[token.Pos]()
	for n := range ast.Preorder(node) {
		value := reflect.ValueOf(n).Elem()
		for i := range value.NumField() {
			field := value.Field(i)
			if field.CanSet() && field.Type() == positionType {
				field.SetInt(0)
			}
		}
	}
}

// The selected literal calls always contain a mode and a key followed by ciphertext.
// Unlike embed.FS blobs, these values need no magic header: a fixed marker
// would make extraction from a binary unnecessarily simple.
func sharedBlobDecodeBody() string {
	keySize := BlobHeaderSize - len(BlobMagic)
	return fmt.Sprintf(`{
mode := input[0]
key := input[1:%d]
decoded := []byte(input[%d:])
for i, b := range decoded {
 k := key[i %% len(key)]
 switch mode {
 case 0: decoded[i] = b ^ k
 case 1: decoded[i] = b - k
 case 2: decoded[i] = b + k
 default: x := b ^ k; decoded[i] = x >> 3 | x << 5
 }
}
return decoded[:len(decoded):len(decoded)]
}`, keySize+1, keySize+1)
}

func encodeSharedBlob(rand *mathrand.Rand, plain []byte) []byte {
	encoded := EncodeBlob(rand, plain)[len(BlobMagic):]
	keySize := BlobHeaderSize - len(BlobMagic)
	key, ciphertext := encoded[:keySize], encoded[keySize:]
	mode := byte(rand.Intn(4))
	for i, b := range plain {
		k := key[i%len(key)]
		switch mode {
		case 0:
			ciphertext[i] = b ^ k
		case 1:
			ciphertext[i] = b + k
		case 2:
			ciphertext[i] = b - k
		case 3:
			ciphertext[i] = (b<<3 | b>>5) ^ k
		}
	}
	return append([]byte{mode}, encoded...)
}
