package thumbnail

// Here, I am simply typing out the example code from the book.

import (
	"log"
	"os"
	"sync"

	"gopl.io/ch8/thumbnail"
)

// makeThumbnails makes thumbnails of the specified files.
func makeThumbnails(filenames []string) {
	for _, f := range filenames {
		if _, err := thumbnail.ImageFile(f); err != nil {
			log.Println(err)
		}
	}
}
// Can be parallelized (because each thumbnail is independent of the others)

// makeThumbnails2 makes thumbnails of the specified files in parallel.
func makeThumbnails2(filenames []string) {
	for _, f := range filenames {
		go thumbnail.ImageFile(f)	// NOTE: ignoring errors
	}
}
// Didn't wait for the goroutines to finish

// makeThumbnails3 makes thumbnails of the specified files in parallel.
// It waits for all the goroutines to finish using an unbuffered channel.
func makeThumbnails3(filenames []string) {
	ch := make(chan struct{})

	for _, f := range filenames {
		go func(f string) {
			thumbnail.ImageFile(f)	// NOTE: ignoring errors
			ch <- struct{}{}
		}(f)	// <-- passing 'f' explicitly before next iteration
	}
	// it wouldn't be an error if the go func is parameterless
	// by relying closure capturing of the loop variable 'f',
	// which keeps changing

	// waiting for the goroutines to finish
	for range filenames {
		<-ch
	}
}

// makeThumbnails4 makes thumbnails of the specified files in parallel.
// It waits for all the goroutines to finish and returns an error if 
// any of the goroutines failed.
// (this version contains a subtle bug due to the use of an unbuffered channel)
func makeThumbnails4(filenames []string) error {
	errors := make(chan error)		// unbuffered channel

	for _, f := range filenames {
		go func(f string) {
			_, err := thumbnail.ImageFile(f)
			errors <- err
		}(f)
	}

	for range filenames {
		if err := <-errors; err != nil {
			return err	// NOTE: incorrect: goroutine leak
			// When the routine returns early due to an error,
			// no routine will be draining the errors channel,
			// so the remaining goroutines will block forever 
			// trying to send to the channel.
		}
	}

	return nil
}

// makeThumbnails5 makes thumbnails of the specified files in parallel.
// It allows all the goroutines to finish and returns an error if 
// any of the goroutines failed.
// (this version fixes the bug in makeThumbnails4 by using a buffered channel)
func makeThumbnails5(filenames []string) (thumbfiles []string, err error) {
	type item struct {
		thumbfile string
		err	   	  error
	}

	ch := make(chan item, len(filenames))	// buffered channel
	for _, f := range filenames {
		go func(f string) {
			thumbfile, err := thumbnail.ImageFile(f)
			ch <- item{thumbfile, err}
		}(f)
	}

	for range filenames {
		it := <-ch
		if it.err != nil {
			return nil, it.err
			// even though we return early, the buffered channel allows 
			// the other goroutines to finish and send their results to 
			// the channel without blocking.
		}
		thumbfiles = append(thumbfiles, it.thumbfile)
	}

	return thumbfiles, nil
}

// makeThumbnails6 makes thumbnails of the specified files in parallel.
// It returns the number of bytes of occupied by the files it creates.
func makeThumbnails6(filenames <-chan string) int64 {
	sizes := make(chan int64)
	var wg sync.WaitGroup

	for f := range filenames {
		wg.Add(1)	// IMPORTANT: this is called before the worker goroutine
		go func(f string) {
			defer wg.Done()
			thumb, err := thumbnail.ImageFile(f)
			if err != nil {
				log.Println(err)
				return
			}
			info, _ := os.Stat(thumb)	// NOTE: ignoring errors
			sizes <- info.Size()
		}(f)
	}

	go func() {
		// due to the use of unbuffered channel, this wg.Wait() 
		// must be called in a separate goroutine to avoid deadlock.
		// Had we placed the wg.Wait() call in the main goroutine, 
		// it would have blocked the main goroutine from draining 
		// the sizes channel and goroutines would have blocked 
		// trying to send to the sizes channel.
		wg.Wait()
		close(sizes)
		// even though the channel is closed,
		// it can still be read from, which allows the for loop 
		// below to terminate gracefully.
	}()

	var total int64
	for size := range sizes {
		total += size
	}
	return total
}