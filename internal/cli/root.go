package cli

import (
	"fmt"
	"os"

	"stefan-fr/internal/stefan"
)

func Run(args []string) int {
	if len(args) == 0 {
		return runServe([]string{})
	}
	switch args[0] {
	case "lambda":
		return runLambda(args[1:])
	case "front":
		return runFront(args[1:])
	case "example":
		return runExample(args[1:])
	case "serve":
		return runServe(args[1:])
	case "help", "-h", "--help":
		printHelp()
		return 0
	case "version":
		fmt.Println("stefan-fr 1.0.0")
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		printHelp()
		return 2
	}
}

func printHelp() {
	fmt.Println(`stefan-fr: one-dimensional Stefan solidification front calculator

Usage:
  stefan-fr                          start HTTP server on :8080
  stefan-fr lambda -Ste 0.13
  stefan-fr front -c 2090 -L 334000 -k 2.22 -alpha 1.16e-6 -T_w -10 -T_f 0 -t 3600
  stefan-fr example -file example/ice-wall.json
  stefan-fr serve -addr :8080

HTTP:
  POST /api/lambda  {"Ste":0.13}
  POST /api/front   {"c":2090,"L":334000,"k":2.22,"alpha":1.16e-6,"T_w":-10,"T_f":0,"t":3600}`)
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, "error:", err)
	return 1
}

func runLambda(args []string) int {
	fs := flagSet("lambda")
	ste := fs.Float64("Ste", 0.13, "Stefan number")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	result, err := stefan.Lambda(*ste)
	if err != nil {
		return fail(err)
	}
	return printJSON(result)
}

func runFront(args []string) int {
	fs := flagSet("front")
	c := fs.Float64("c", 2090, "specific heat")
	l := fs.Float64("L", 334000, "latent heat")
	k := fs.Float64("k", 2.22, "conductivity")
	alpha := fs.Float64("alpha", 1.16e-6, "diffusivity")
	tw := fs.Float64("T_w", -10, "wall temperature")
	tf := fs.Float64("T_f", 0, "freezing temperature")
	t := fs.Float64("t", 3600, "time")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	result, err := stefan.Evaluate(stefan.Input{
		Materials: stefan.Materials{Cp: *c, L: *l, K: *k, Alpha: *alpha},
		TWall:     *tw, TFreeze: *tf, T: *t,
	})
	if err != nil {
		return fail(err)
	}
	return printJSON(result)
}

func runExample(args []string) int {
	fs := flagSet("example")
	file := fs.String("file", "example/ice-wall.json", "scenario JSON file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	scenario, err := stefan.LoadScenario(*file)
	if err != nil {
		return fail(err)
	}
	result, err := stefan.RunScenario(scenario)
	if err != nil {
		return fail(err)
	}
	return printJSON(result)
}

func loadExample(path string) (stefan.Scenario, error) {
	return stefan.LoadScenario(path)
}

func ExamplePaths() []string {
	return stefan.ScenarioPaths()
}
