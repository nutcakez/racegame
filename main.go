package main

import (
	"fmt"
	"math/rand/v2"
	"time"
	// "os"
	// "os/exec"
)

const (
	minRoadWidth = 3
	maxRoadWidth = 6
)

func main() {
	// fmt.Println("Starting the game...")
	// cmd := exec.Command("clear")
	// cmd.Stdout = os.Stdout
	// cmd.Run()
	// walls := make([][]int, 10)
	// updateWalls(walls)

	for {
		fmt.Println("X     XXXXX")
		time.Sleep(500 * time.Millisecond)
	}
}

func getRandomWall(left, right, width int) string {
	newWidth := getRoadLength(width)

	makeChange := rand.IntN(2) == 0

	if makeChange {
		if newWidth < width {
			return fmt.Sprintf("X%*sX", left+newWidth-1, "")
		} else if newWidth > width {
			return fmt.Sprintf("X%*sX", left+newWidth-1, "")
		}
	}
}

func getRoadLength(prevRoadWidth int) int {
	if prevRoadWidth == minRoadWidth {
		if rand.IntN(2) == 0 {
			return prevRoadWidth
		} else {
			return prevRoadWidth + 1
		}
	}

	if prevRoadWidth == maxRoadWidth {
		if rand.IntN(2) == 0 {
			return prevRoadWidth
		} else {
			return prevRoadWidth - 1
		}
	}

	var newWidth int
	switch outcome := rand.IntN(3); outcome {
	case 0:
		return prevRoadWidth
	case 1:
		newWidth = prevRoadWidth + 1
	case 2:
		newWidth = prevRoadWidth - 1
	}

	if newWidth < minRoadWidth {
		return minRoadWidth
	}
	if newWidth > maxRoadWidth {
		return maxRoadWidth
	}

	return newWidth
}
