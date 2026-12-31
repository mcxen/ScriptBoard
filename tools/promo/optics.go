package main

import "github.com/egoist/mygo/ui/shader"

var atmosphere = shader.MustCompile(`package main

var Time float
var Energy float
var Lift float
var Light float

func hash(point vec2) float {
	cell := fract(vec3(point.xyx)*vec3(.1031,.1030,.0973))
	cell += dot(cell,cell.yzx+33.33)
	return fract((cell.x+cell.y)*cell.z)
}

func Fragment(dst vec4, pos vec2) vec4 {
	uv := (pos-rectSize()*.5)/rectSize().y
	phase := Time*.64
	blue := vec3(.24,.61,1)
	warm := vec3(1,.57,.26)
	base := vec3(.013,.019,.032)
	beam := uv.x*.66+uv.y*.76+sin(phase)*.48
	base += blue*(.037+.09*exp(-abs(beam)*4.0))*exp(-length(uv+vec2(.42,.53))*1.9)
	base += warm*.068*exp(-length(uv-vec2(.91,.27))*3.1)
	base += blue*.064*exp(-length(uv-vec2(.61,-.1))*2.9)
	if Energy>.001 {
		threads := vec3(0)
		for index:=0; index<76; index++ {
			depth := float(index)/75
			wave := uv.x*(2.8+depth*.9)-phase
			rise := .13*sin(wave+depth*5.3)+.07*sin(wave*1.36+phase*1.7+depth*2)
			rise += .047*sin(4.3*wave+depth*8+phase*1.4)*sin(depth*3.14)
			height := (depth-.5)*.52 + rise + Lift
			dist := abs(uv.y-height)
			focus := pow(abs(depth-.56)*1.8,4)
			width := .00082 + focus*.006
			hue := mix(blue,warm,smoothstep(.53,.62,depth))
			travel := uv.x-.79*sin(phase+depth*3.1)
			hue += vec3(.86,.89,1)*.45*exp(-abs(travel)*6)
			power := .085+.47*pow(max(0,cos(depth*24+phase*2)),12)
			power *= .42+1.28*exp(-abs(travel)*7)
			strand := width*width/(dist*dist+width*width)
			threads += hue*power*(strand*(.00085/width)+.019*exp(-dist*30))
		}
		base += Energy*threads
	}
	for layer:=0; layer<4; layer++ {
		speed := float(layer)+1
		cell := uv*(38/speed)+vec2(phase*.5,-phase*.24)
		seed := hash(floor(cell))
		local := fract(cell)-vec2(.1+.8*seed,.1+.8*fract(seed*86))
		radius := length(local)
		glow := .00016/(radius*radius+.00021)
		base += mix(blue,warm,seed)*glow*pow(seed,4)*(.5+.5*sin(Time+seed*54))
	}
	base *= 1.14-.44*length(uv)
	base = mix(base,vec3(.92,.922,.94)-.16*length(uv)-.09*abs(beam),Light)
	base += (hash(dst.xy+fract(Time)*700)-.5)*.019
	return vec4(base,1)
}
`)

var bento = shader.MustCompile(`package main

var Spin vec3
var Distance float
var Spread float
var Key float

func turn(point vec2, angle float) vec2 {
	return point*cos(angle)+vec2(-point.y,point.x)*sin(angle)
}

func tile(point vec3, center vec2, extent vec2, offset float) float {
	local := point-vec3(center*(1+Spread),offset*Spread)
	edge := abs(local.xy)-extent+.076
	outline := length(max(edge,vec2(0)))+min(max(edge.x,edge.y),0)-.076
	box := vec2(outline,abs(local.z)-.072)+.017
	return length(max(box,vec2(0)))+min(max(box.x,box.y),0)-.017
}

func scene(point vec3) float {
	left := tile(point,vec2(-.281,-.281),vec2(.219),.58)
	right := tile(point,vec2(.281,-.374),vec2(.219,.126),-.6)
	bottom := tile(point,vec2(-.281,.281),vec2(.219),-.25)
	tall := tile(point,vec2(.281,.188),vec2(.219,.312),.2)
	return min(min(left,right),min(bottom,tall))
}

func transform(point vec3) vec3 {
	first := vec3(turn(point.xy,Spin.z),point.z)
	second := vec3(first.x,turn(first.yz,Spin.x))
	last := turn(second.xz,Spin.y)
	return vec3(last.x,second.y,last.y)
}

func Fragment(dst vec4, pos vec2) vec4 {
	uv := (pos-rectSize()*.5)/rectSize().y
	eye := transform(vec3(0,0,-Distance))
	ray := transform(normalize(vec3(uv,1.45)))
	travel := max(0,Distance-1.4)
	point := eye
	for stepIndex:=0;stepIndex<54;stepIndex++ {
		point = eye+ray*travel
		delta := scene(point)
		if delta<.00025 || travel>Distance+1.8 {
			break
		}
		travel += delta
	}
	if scene(point)>.0006 { return vec4(0) }
	eps := vec2(.00035,0)
	normal := normalize(vec3(scene(point+eps.xyy)-scene(point-eps.xyy),
		scene(point+eps.yxy)-scene(point-eps.yxy),scene(point+eps.yyx)-scene(point-eps.yyx)))
	reflection := reflect(ray,normal)
	facing := max(0,dot(normal,-ray))
	strip := reflection.x*.73+reflection.y*.46+Key
	edge := 1-smoothstep(.86,1,normal.z*(-1))
	tone := .96
	if point.x>0 && point.y < -.155 {tone=.57}
	if point.x<0 && point.y>0 {tone=.44}
	if point.x>0 && point.y>-.155 {tone=.84}
	silver := vec3(.88,.93,1)*tone
	color := silver*(.84+.15*point.x-.21*point.y+.2*reflection.y)
	color = mix(color,vec3(.04,.063,.106),edge*.94)
	color += vec3(.64,.82,1)*exp(-abs(strip)*13)*(.42+edge)
	color += vec3(1,.68,.39)*pow(max(0,-reflection.x*.84+reflection.y*.54),10)*1.2
	color += vec3(.5,.72,1)*pow(max(0,reflection.x*.55-reflection.y*.83),7)*1.2
	color += vec3(.62,.78,1)*pow(1-facing,3)
	color += (fract(sin(dot(pos.xy,vec2(.24,121.1)))*63)-.5)*.028
	return vec4(color,1)
}
`)

var screen = shader.MustCompile(`package main

var Center vec2
var Size vec2
var Angle vec3
var Radius float
var Sweep float
var Alpha float
var Wipe float
var Inset float

func rotatePair(point vec2, angle float) vec2 {
	return point*cos(angle)+vec2(-point.y,point.x)*sin(angle)
}

func local(point vec3) vec3 {
	first := vec3(rotatePair(point.xy,Angle.z),point.z)
	next := rotatePair(first.xz,Angle.y)
	return vec3(next.x,rotatePair(vec2(first.y,next.y),Angle.x))
}

func Fragment(dst vec4,pos vec2) vec4 {
	eye := local(vec3(0,0,-1180))
	ray := local(vec3(pos-Center,1180))
	if ray.z<1 {return vec4(0)}
	surface := eye-ray*(eye.z/ray.z)
	edge := abs(surface.xy)-Size*.5+Radius
	dist := length(max(edge,vec2(0)))+min(max(edge.x,edge.y),0)-Radius
	if dist>68 {return vec4(0)}
	shadow := .69*exp(-max(dist,0)*.055)
	if dist>3 {return vec4(0,0,0,shadow*Alpha)}
	uv := surface.xy/Size+.5
	point := uv*(image0Size()-2*Inset)+Inset
	color := image0Sample(point).rgb
	zone := uv.x+uv.y*.24
	if Wipe>0 {
		color=mix(color,image1Sample(point).rgb,smoothstep(zone-.02,zone+.02,Wipe))
		color+=vec3(.7,.86,1)*.26*exp(-abs(Wipe-zone)*45)
	}
	sheen := exp(-abs(zone-Sweep)*8)
	color += vec3(.55,.71,1)*(.026*(1-uv.y)+.1*sheen)
	rim := vec3(.12,.15,.2)+vec3(.7,.84,1)*(.2+.73*sheen)*(.5+.5*cos(uv.x*10+uv.y*4))
	color = mix(color,rim,smoothstep(-1.4,-.45,dist))
	color *= 1-.7*smoothstep(0,1.8,dist)
	coverage := 1-smoothstep(1.4,2.5,dist)
	return vec4(color*coverage,mix(shadow,1,coverage))*Alpha
}
`)
