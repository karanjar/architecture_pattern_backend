package main

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtkey = []byte("my-super-secret-key-that-is-kEWFK:NFefewfp" +
	"ewj" +
	"ewjfwer'fnwgrewnrrveryn'fnfn'nff'nffb;bnernebllsbg;psnsrnrrslbg" +
	"gt'tgtht;ggtgt;ngts;gnngergergrgrgugseerogernlrewkgrrkgrckghpgiergrfk-long-1234567890")

func main() {
	//singletone.Singletonepattern()
	//factory.Factorypattern()
	//observer.Observerpattern()
	//decorator.Decoratorpattern()
	claim := &jwt.RegisteredClaims{
		Issuer:    "test",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		Subject: "test ]0rgregregrgerrefweg[rgr]gfrgj" +
			"aer]jgergo9errefrgrdwgwewGlewjwf",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)

	tokenstring, err := token.SignedString(jwtkey)
	if err != nil {
		fmt.Println("error signing claims", err)
	}
	fmt.Println(tokenstring)
}
