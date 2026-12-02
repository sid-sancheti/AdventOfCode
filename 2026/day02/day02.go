package main

import (
  "bytes"
  "fmt"
  "os"
)

func Part1() int {
  // The pathing is given as roygbvroygbvroygbvroygbv....
  // We can use the fact that the characters have a period of 6. 

  // First, we need to parse the input

  content, err := os.ReadFile("input.txt")
  if err != nil {
    fmt.Fprintln(os.Stderr, "error: couldn't open file:", err)
    os.Exit(1)
  }

  // We need to read in a single line as a string.
  input := string(content)

  // We will continuously add the result of a mod
  // Think of it like a switch statement, and we're trying to solve an equation
  // our current position is given as pos (init to 0)
  // If the first jump is   
  // We looking at it, every jump will be between 1 and 6, guaranteed.

  // Solve for x:
  // When command is r:
  // pos + (x + 1 mod 5)  mod 6 === 0
  // Could we leverage negatives (-1, ... , -5)? I think that's the trick
  // Let's think this through
  // -1 === 5 mod 6
  // -5 === 1 mod 6

  var sum, pos int
  for _, step := range input {
    if step == 'r' {
      sum += ((((0 - pos - 1) % 6) + 6) % 6) + 1
      pos = 0
    } else if step == 'o' {
      sum += ((((1 - pos - 1) % 6) + 6) % 6) + 1
      pos = 1
    } else if step == 'y' {
      sum += ((((2 - pos - 1) % 6) + 6) % 6) + 1
      pos = 2
    } else if step == 'g' {
      sum += ((((3 - pos - 1) % 6) + 6) % 6) + 1
      pos = 3
    } else if step == 'b' {
      sum += ((((4 - pos - 1) % 6) + 6) % 6) + 1
      pos = 4
    } else if step == 'v' {
      sum += ((((5 - pos - 1) % 6) + 6) % 6) + 1
      pos = 5
    } else {
      break
    }
  }

  // Let's think through an example.
  // Imagine we are on b, and we want to get to r.
  // Goal: sum += 2
  // init_pos = 4
  // fin_pos = 0
  // (4 - 5) % 6 + 5 == -1 % 6 + 5 = 5 + 5 = 6.
  return sum
}


func Part2() int {
  // I'm really tired, so I'll just go over the implementation plan
  // Create a map of runes (key) and int (value)
  // Iterate through the input and increment count for each character
  // Then create a new command set starting with r, then v, b, g, y, and finally o.
  // Most hops will largely be 6, unless we're switching from one character to another. Then, we likely jump like 5.
  // There is no y in the input, but for the spirit of the challenge, don't cheese it.
  // Maintain a current pos and current letter variable. Calculate new hop distance whenever the character changes. Then, use the algorithm from part 1.
  data, err := os.ReadFile("input.txt")
  if err != nil {
    fmt.Fprintln(os.Stderr, "error: couldn't open input file", err)
    os.Exit(1)
  }
  input := string(data)
  
  var m = make(map[rune]int)

  for _, char := range input {
    m[char] += 1
  }

  var new_input []byte
  new_input = append(new_input, bytes.Repeat([]byte("r"), m['r'])...)
  new_input = append(new_input, bytes.Repeat([]byte("v"), m['v'])...)
  new_input = append(new_input, bytes.Repeat([]byte("b"), m['b'])...)
  new_input = append(new_input, bytes.Repeat([]byte("g"), m['g'])...)
  new_input = append(new_input, bytes.Repeat([]byte("y"), m['y'])...)
  new_input = append(new_input, bytes.Repeat([]byte("o"), m['o'])...)
  
  fmt.Println(string(new_input))

  var sum, pos int
  for _, step := range new_input {
    if step == 'r' {
      sum += ((((0 - pos - 1) % 6) + 6) % 6) + 1
      pos = 0
    } else if step == 'o' {
      sum += ((((1 - pos - 1) % 6) + 6) % 6) + 1
      pos = 1
    } else if step == 'y' {
      sum += ((((2 - pos - 1) % 6) + 6) % 6) + 1
      pos = 2
    } else if step == 'g' {
      sum += ((((3 - pos - 1) % 6) + 6) % 6) + 1
      pos = 3
    } else if step == 'b' {
      sum += ((((4 - pos - 1) % 6) + 6) % 6) + 1
      pos = 4
    } else if step == 'v' {
      sum += ((((5 - pos - 1) % 6) + 6) % 6) + 1
      pos = 5
    } else {
      break
    }
  }

  return sum
  
}

func main() {
  part1_sol := Part1()
  part2_sol := Part2()
  
  fmt.Println("Part 1:", part1_sol)
  fmt.Println("Part 2:", part2_sol)
}
