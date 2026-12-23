package main

import "fmt"

func calc(a int, op string, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			result = 0
			err = fmt.Errorf("calc %d %s %d: %v", a, op, b, r)
		}
	}()

	switch op {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		return a / b, nil
	case "%":
		return a % b, nil
	case "^":
		if b < 0 {
			panic("negative exponent")
		}
		res := 1
		for i := 0; i < b; i++ {
			res *= a
		}
		return res, nil
	default:
		panic(fmt.Sprintf("unknown operator %q", op))
	}
}

func main() {
	ops := []struct {
		a  int
		op string
		b  int
	}{
		{7, "+", 5},
		{7, "-", 12},
		{7, "*", 6},
		{7, "/", 2},
		{7, "/", 0},
		{7, "%", 0},
		{2, "^", 10},
		{2, "^", -1},
		{7, "?", 5},
	}

	for _, o := range ops {
		res, err := calc(o.a, o.op, o.b)
		if err != nil {
			fmt.Printf("%d %s %d -> error: %v\n", o.a, o.op, o.b, err)
		} else {
			fmt.Printf("%d %s %d = %d\n", o.a, o.op, o.b, res)
		}
	}

	fmt.Println("calculator still running")
}
