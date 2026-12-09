//kage:unit pixels

package main

var Extent vec2
var Center vec2
var Size vec2
var Maxiter int

func Fragment(dstPos vec4) vec4 {
	p := (dstPos.xy/Size-0.5)*Extent+Center
	var re, im float
	var re2, im2 float
	var count int
	for ii:=0 ; ii < 8193;  ii++ {
		re2 = re*re - im*im + p.x
		im2 = 2*re*im + p.y
		re = re2
		im = im2
		if re*re + im*im >= 4 {
			break
		}
		if ii >= Maxiter {
			return vec4(0.0, 0.0, 0.0, 1.0)
		}
		count++
	}

	v := min(1, float(count)/float(Maxiter))

	a := 0.5
	b := 0.5
	c := 1.0
	d := vec4(0.0, 0.1, 0.2, 0.0)

	// golden Inigo Quilez style colormap
	return a+b*cos(2*3.14159265*(c*v+d))
}


