package main

import (
	"fmt"
	"learnpackage/compoundinterest"
	"learnpackage/simpleinterest"
)

func main() {
	p := 5000.0
	r := 10.0
	t := 2.0
	si := simpleinterest.Calculate(p, r, t)
	fmt.Println("Simple interest is", si)
	n:=1
	time:=2
	ci:=compoundinterest.CalculateCompoound(p,r,time,n)
	fmt.Println("CompoundInterest",ci)
}
