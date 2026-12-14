// Command paramcheck demonstrates the parameter-count linter.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const sample = `package example

import "context"

func CreateOrder(ctx context.Context, customerID, currency, address, coupon string, items ...string) {}

type OrderParams struct {
	CustomerID, Currency, Address, Coupon string
	Items                                 []string
}

func CreateOrderWithParams(ctx context.Context, params OrderParams) {}
`

func main() {
	if err := demo(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func demo() error {
	dir, err := os.MkdirTemp("", "paramcheck-")
	if err != nil {
		return err
	}
	file := filepath.Join(dir, "orders.go")
	if err := os.WriteFile(file, []byte(sample), 0644); err != nil {
		return err
	}
	fmt.Println("Example source:", file)
	fmt.Println("Checking CreateOrder and CreateOrderWithParams (expected one warning)")

	cmd := exec.Command("go", "run", "./cmd/paramcheck", "-max", "5", file)
	cmd.Stderr = os.Stderr
	output, err := cmd.Output()
	fmt.Print(string(output))
	if err != nil {
		return fmt.Errorf("run paramcheck: %w", err)
	}
	want := fmt.Sprintf("%s:5:6: CreateOrder has 6 parameters (maximum 5). Consider grouping related parameters in a struct.", file)
	if strings.TrimSpace(string(output)) != want {
		return fmt.Errorf("expected exactly one warning for CreateOrder")
	}
	return nil
}
