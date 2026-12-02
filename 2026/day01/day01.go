package main

import (
  "bufio"
  "fmt"
  "os"
  "strconv"
  "strings"
)

// Find the 3 most common numbers in the list
// We want to operate in O(N), so think in that sense.
// Looking at all the inputs, they are all < 1000. We could
// initialize an array of size 1000. Increment each index by 1
// when we find the number.

// Important question: are we guaranteed to only find 3 numbers that appear
// the most?

// Could we sort a list?
// We could maintain three variables with the indices of the 3 most common
// numbers

func Part1() int{
  var counts [1000]int
  idx1, idx2, idx3 := -1, -1, -1

  file, err := os.Open("input.txt")
  if err != nil {
    fmt.Println(err)
  }
  defer file.Close()

  scanner := bufio.NewScanner(file)
  if scanner == nil {
    fmt.Println("Error creating a scanner")
  }

  for scanner.Scan() {
    line := strings.TrimSpace(scanner.Text())
    num, err := strconv.Atoi(line)
    if err != nil {
      fmt.Println("Error converting number to int")
    }

    counts[num]++

    if idx1 == -1 || counts[num] > counts[idx1] {
      idx3 = idx2
      idx2 = idx1
      idx1 = num
    } else if num != idx1 && (idx2 == -1 || counts[num] > counts[idx2]) {
      idx3 = idx2
      idx2 = num
    } else if num != idx1 && num != idx2 && (idx3 == -1 || counts[num] > counts[idx3]) {
      idx3 = num
    }
  }
  fmt.Println(idx1, idx2, idx3)
  return idx1 * idx2 * idx3
}

func Part2() int{
  var counts [1000]int
  idx1, idx2, idx3 := -1, -1, -1

  file, err := os.Open("input.txt")
  if err != nil {
    fmt.Println(err)
  }
  defer file.Close()

  scanner := bufio.NewScanner(file)
  if scanner == nil {
    fmt.Println("Error creating a scanner")
  }

  for scanner.Scan() {
    line := strings.TrimSpace(scanner.Text())
    num, err := strconv.Atoi(line)
    if err != nil {
      fmt.Println("Error converting number to int")
    }

    counts[num]++
  }

  for i := range counts {
    
    if counts[i] == 0 {
      continue
    }

    if idx1 == -1 || counts[i] < counts[idx1] {
      idx3 = idx2
      idx2 = idx1
      idx1 = i
    } else if idx1 != i && (idx2 == -1 || counts[i] < counts[idx2]) {
      idx3 = idx2
      idx2 = i
    } else if idx2 != i && idx1 != i && (idx3 == -1 || counts[i] < counts[idx3]) {
      idx3 = i
    }
  }
  
  fmt.Println(idx1, idx2, idx3)
  return idx1 * idx2 * idx3
}

func main() {
  part1_sol := Part1()
  fmt.Println("Part1:", part1_sol)

  part2_sol := Part2()
  fmt.Println("Part2:", part2_sol)
}
