package main

import (
	"fmt"

	"github.com/browserutils/kooky"
	"github.com/browserutils/kooky/browser/chrome"
	"github.com/browserutils/kooky/browser/firefox"
)

func main() {
	// Baca cookies dari Chrome (default profile)
	fmt.Println("=== Cookies dari Chrome ===")
	for _, cookie := range kooky.ReadCookies(chrome.NewCookieStore()) {
		fmt.Printf("%s=%s; domain=%s; path=%s; secure=%v; expires=%v\n",
			cookie.Name, cookie.Value, cookie.Domain, cookie.Path, cookie.Secure, cookie.Expires)
	}

	// Baca cookies dari Firefox (default profile)
	fmt.Println("\n=== Cookies dari Firefox ===")
	for _, cookie := range kooky.ReadCookies(firefox.NewCookieStore()) {
		fmt.Printf("%s=%s; domain=%s; path=%s; secure=%v; expires=%v\n",
			cookie.Name, cookie.Value, cookie.Domain, cookie.Path, cookie.Secure, cookie.Expires)
	}
}
