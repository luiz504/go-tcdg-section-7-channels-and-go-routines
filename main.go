package main

import (
	"fmt"
	"net/http"
	"time"
)

type Message struct {
	Link   string
	Status string
}

func checkLinkWithChannel(link string, c chan string) {
	_, err := http.Get(link)
	if err != nil {
		c <- link + " might be down 😭"
		return
	}

	c <- link + " is up ✅"
}

func checkLinkWithChannelMessage(link string, c chan Message) {
	_, err := http.Get(link)
	if err != nil {
		c <- Message{Link: link, Status: "might be down 😭"}
		return
	}

	c <- Message{Link: link, Status: "is up ✅"}
}

func main() {
	links := []string{
		"https://www.google.com",
		"https://www.facebook.com",
		"https://www.amazon222.com",
		"https://www.youtube.com",
		"https://www.reddit.com",
		"https://www.twitter.com",
		"https://www.github.com",
		"https://www.linkedin.com",
	}

	//Sequential execution => wait till finished `checkLink` function then continue the loop
	// for _, link := range links {
	// 	checkLink(link)
	// }

	// c := make(chan string)

	// // //Concurrent execution => run `checkLink` function concurrently
	// for _, link := range links {
	// 	go checkLinkWithChannel(link, c)
	// 	// fmt.Println(<-c)
	// }

	// for l := range c {
	// 	fmt.Println(l)
	// 	go func() {
	// 		time.Sleep(5 * time.Second)
	// 		checkLinkWithChannel(l, c)
	// 	}()
	// }

	mc := make(chan Message)

	for _, link := range links {
		go checkLinkWithChannelMessage(link, mc)
	}

	for m := range mc {
		fmt.Println("Link", m.Link, "| Status:", m.Status)

		go func() {
			time.Sleep(5 * time.Second)
			checkLinkWithChannelMessage(m.Link, mc)
		}()
	}

}
