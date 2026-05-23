
# [Section 7 | Go: The Complete Developer's Guide](https://www.udemy.com/course/go-the-complete-developers-guide/)

The goal of this project is to create a kinda of health check on some popular web pages, and explore
`channels` and `go routines` in Go.

## Dev Notes: JS/TS → Go

**Impressions:**:

* The default behavior of the `for` loop calling the `http.Get`, is like the awaited behavior in JS/TS, even in the for loop,
it will wait for the response, and then continue the loop.

* When compiled the code, we have by default a Main Go Routine, that executes our code sequentially like:
![alt text](image.png)
<small> When the http.get is running, it blocks the main routine that locks the execution of the program, and the main routine will continue only when the http.get is finished.</small>

**Go Routine process/exploration first impressions:**

* The `go` keyword seems very strait forward, but till now it didn't click lets write down some notes:
  * The main routine, reach a `go` keyword, apparently starts its execution and if it reaches a blocking call, it will get back to the main routine, to it runs the next line.
    * When it gets back the the blocked call?
    * It doesn't fell like a Promise.All from JS/TS.
* initial effects: my prints were gone, not printing anything in the terminal.
* Apparently, by default, `go` runs in a single core, and the scheduler manages the goroutines, concurrency wise.
* And it apparently can runs in parallel too, when enabling some configurations to run in multiple cores, and them the scheduler can manage the goroutines to run in parallel
pointing them to run in different cores.
* Channels are the way to communicate between goroutines, and they are the way to synchronize goroutines.
* Channels are typed, and it cannot change on the fly.
* The behavior of not printing anything in the terminal, was caused by the fact of the main routine, ran the `for` loop,
spawned the goroutines, but it didn't wait for the goroutines to finish, then it reached the end of code and exited.
* Implementing the current channel, it apparently exited after the first channel message received, lets try to fix it, on the next class.
* One dummy way to make the main routine wait all the children goroutines is spawning the same length of children routines with channel blocking listeners,
but it is not a the better way, lets find out on the next class.

--

App evolution - instead of calling the address one time, we will call it multiple times, to keep checking its status.

* the `for` approach is even worse, they have the `for {}` loop, just run till the end of times :)
* The for loop is the way to go, seems hacky, but is the Go way to do it apparently.
* The the Anonymous function here seems to be called Literal function. (some other languages call it Lambda function)

* Wired behavior, the recall loop behaves differently when the channel has transit a string or a struct, the struct one
seems logic, but the string one kinda stacks the messages on subsequent calls.
⚠️ Go Gotcha: Loop Variable Capture
Problem: Goroutines using loop variables via closures point to the same memory address, causing them to read the wrong (often final) value as the loop races ahead.
Fix: Pass the variable as an explicit argument to the literal function to copy its value at that exact moment.
