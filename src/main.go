package main

import (
	"fmt"
	"log"
	"runtime"

	"go-palette-render/packages/gl/v3.3-core/gl"
	"go-palette-render/packages/glfw"
)

const (
	width  = 640
	height = 480
)

const (
	numPalettes = 4
)

var (
	currentPalette = 0
	paletteArray   uint32
)

func init() {
	// GLFW event handling must run on the main OS thread
	runtime.LockOSThread()
}

func main() {
	if err := glfw.Init(); err != nil {
		log.Fatalln("failed to initialize glfw:", err)
	}
	defer glfw.Terminate()

	glfw.WindowHint(glfw.Resizable, glfw.False)
	glfw.WindowHint(glfw.ContextVersionMajor, 3)
	glfw.WindowHint(glfw.ContextVersionMinor, 3)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)

	window, err := glfw.CreateWindow(width, height, "Paletted Texture Demo - Texture Array", nil, nil)
	if err != nil {
		panic(err)
	}
	window.MakeContextCurrent()

	// Initialize Glow
	if err := gl.Init(); err != nil {
		panic(err)
	}

	version := gl.GoStr(gl.GetString(gl.VERSION))
	fmt.Println("OpenGL version", version)

	// Configure global settings
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)

	// Create the main texture and palette array
	mainTexture := createMainTexture()
	paletteArray = createPaletteArray()

	// Set up shaders
	program := initShaders()

	// Set up vertex data
	vao := setupVertexData()

	// Set texture units and uniform
	gl.UseProgram(program)
	mainTexLoc := gl.GetUniformLocation(program, gl.Str("mainTexture\x00"))
	paletteArrayLoc := gl.GetUniformLocation(program, gl.Str("paletteArray\x00"))
	currentPaletteLoc := gl.GetUniformLocation(program, gl.Str("currentPalette\x00"))

	gl.Uniform1i(mainTexLoc, 0)
	gl.Uniform1i(paletteArrayLoc, 1)
	gl.Uniform1i(currentPaletteLoc, int32(currentPalette))

	// Set up input callbacks
	window.SetKeyCallback(keyCallback)

	for !window.ShouldClose() {
		gl.ClearColor(0.2, 0.2, 0.2, 1.0)
		gl.Clear(gl.COLOR_BUFFER_BIT)

		// Update current palette uniform
		gl.UseProgram(program)

		// Bind palette array (main texture is bound in RenderTexture)
		gl.ActiveTexture(gl.TEXTURE1)
		gl.BindTexture(gl.TEXTURE_2D_ARRAY, paletteArray)

		// Render multiple textures with different palettes
		RenderTexture(program, vao, mainTexture, 0, 0, 240, 240, 0)     // Top-left with palette 0 (red)
		RenderTexture(program, vao, mainTexture, 240, 0, 240, 240, 1)   // Top-right with palette 1 (green)
		RenderTexture(program, vao, mainTexture, 0, 240, 240, 240, 2)   // Bottom-left with palette 2 (yellow)
		RenderTexture(program, vao, mainTexture, 240, 240, 240, 240, 3) // Bottom-right with palette 3 (purple-cyan)

		window.SwapBuffers()
		glfw.PollEvents()
	}
}

func createMainTexture() uint32 {
	var texture uint32
	gl.GenTextures(1, &texture)
	gl.BindTexture(gl.TEXTURE_2D, texture)

	// Create 256x256 R8 texture with gradual horizontal values
	data := make([]byte, 256*256)
	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			data[y*256+x] = byte(x) // Gradual horizontal gradient
		}
	}

	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.R8, 256, 256, 0, gl.RED, gl.UNSIGNED_BYTE, gl.Ptr(data))
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)

	return texture
}

func createPaletteArray() uint32 {
	var texture uint32
	gl.GenTextures(1, &texture)
	gl.BindTexture(gl.TEXTURE_2D_ARRAY, texture)

	// Create array with numPalettes palettes (layers), each 256x1 RGBA
	const paletteWidth = 256
	const paletteHeight = 1

	// Allocate data for all palettes
	data := make([]byte, numPalettes*paletteWidth*4) // RGBA for all palettes

	// Palette 0: Gradual red
	for j := 0; j < paletteWidth; j++ {
		idx := j * 4
		data[idx] = byte(j) // R
		data[idx+1] = 0     // G
		data[idx+2] = 0     // B
		data[idx+3] = 255   // A
	}

	// Palette 1: Gradual green
	for j := 0; j < paletteWidth; j++ {
		idx := (paletteWidth + j) * 4
		data[idx] = 0         // R
		data[idx+1] = byte(j) // G
		data[idx+2] = 0       // B
		data[idx+3] = 255     // A
	}

	// Palette 2: Gradual yellow (red + green)
	for j := 0; j < paletteWidth; j++ {
		idx := (2*paletteWidth + j) * 4
		data[idx] = byte(j)   // R
		data[idx+1] = byte(j) // G
		data[idx+2] = 0       // B
		data[idx+3] = 255     // A
	}

	// Palette 3: Purple to cyan (red+blue to green+blue)
	for j := 0; j < paletteWidth; j++ {
		idx := (3*paletteWidth + j) * 4
		if j < 128 {
			// Purple to blue
			data[idx] = byte(255 - j*2) // R
			data[idx+1] = 0             // G
			data[idx+2] = byte(j * 2)   // B
		} else {
			// Blue to cyan
			data[idx] = 0                     // R
			data[idx+1] = byte((j - 128) * 2) // G
			data[idx+2] = 255                 // B
		}
		data[idx+3] = 255 // A
	}

	// Allocate storage for the texture array
	gl.TexImage3D(
		gl.TEXTURE_2D_ARRAY,
		0,                // mipmap level
		gl.RGBA,          // internal format
		paletteWidth,     // width
		paletteHeight,    // height
		numPalettes,      // depth (number of layers)
		0,                // border
		gl.RGBA,          // format
		gl.UNSIGNED_BYTE, // type
		gl.Ptr(data),     // data
	)

	// Set texture parameters
	gl.TexParameteri(gl.TEXTURE_2D_ARRAY, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D_ARRAY, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D_ARRAY, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D_ARRAY, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)

	return texture
}

func initShaders() uint32 {
	vertexShaderSource := `#version 330 core
layout (location = 0) in vec2 aPos;
layout (location = 1) in vec2 aTexCoord;

out vec2 TexCoord;

void main() {
    gl_Position = vec4(aPos, 0.0, 1.0);
    TexCoord = aTexCoord;
}` + "\x00"

	fragmentShaderSource := `#version 330 core
in vec2 TexCoord;
out vec4 FragColor;

uniform sampler2D mainTexture;
uniform sampler2DArray paletteArray;
uniform int currentPalette;

void main() {
    // Sample the index from the main texture
    float index = texture(mainTexture, TexCoord).r;

    // Create 3D texture coordinate for palette array lookup
    // x = index, y = 0, z = palette layer
    vec3 paletteCoord = vec3(index, 0.0, float(currentPalette));

    // Look up the color in the palette array
    FragColor = texture(paletteArray, paletteCoord);
}` + "\x00"

	vertexShader, err := compileShader(vertexShaderSource, gl.VERTEX_SHADER)
	if err != nil {
		panic(err)
	}

	fragmentShader, err := compileShader(fragmentShaderSource, gl.FRAGMENT_SHADER)
	if err != nil {
		panic(err)
	}

	program := gl.CreateProgram()
	gl.AttachShader(program, vertexShader)
	gl.AttachShader(program, fragmentShader)
	gl.LinkProgram(program)

	var status int32
	gl.GetProgramiv(program, gl.LINK_STATUS, &status)
	if status == gl.FALSE {
		var logLength int32
		gl.GetProgramiv(program, gl.INFO_LOG_LENGTH, &logLength)
		log := make([]byte, logLength)
		gl.GetProgramInfoLog(program, logLength, nil, &log[0])
		panic(fmt.Sprintf("failed to link program: %s", string(log)))
	}

	gl.DeleteShader(vertexShader)
	gl.DeleteShader(fragmentShader)

	return program
}

func compileShader(source string, shaderType uint32) (uint32, error) {
	shader := gl.CreateShader(shaderType)
	csources, free := gl.Strs(source)
	gl.ShaderSource(shader, 1, csources, nil)
	free()
	gl.CompileShader(shader)

	var status int32
	gl.GetShaderiv(shader, gl.COMPILE_STATUS, &status)
	if status == gl.FALSE {
		var logLength int32
		gl.GetShaderiv(shader, gl.INFO_LOG_LENGTH, &logLength)
		log := make([]byte, logLength)
		gl.GetShaderInfoLog(shader, logLength, nil, &log[0])
		return 0, fmt.Errorf("failed to compile %v: %v", source, string(log))
	}

	return shader, nil
}

func setupVertexData() uint32 {
	// Vertex data for a basic quad (will be updated in RenderTexture)
	vertices := []float32{
		// positions   // texture coords
		-0.5, -0.5, 0.0, 0.0,
		0.5, -0.5, 1.0, 0.0,
		0.5, 0.5, 1.0, 1.0,

		-0.5, -0.5, 0.0, 0.0,
		0.5, 0.5, 1.0, 1.0,
		-0.5, 0.5, 0.0, 1.0,
	}

	var vao, vbo uint32
	gl.GenVertexArrays(1, &vao)
	gl.GenBuffers(1, &vbo)

	gl.BindVertexArray(vao)
	gl.BindBuffer(gl.ARRAY_BUFFER, vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(vertices)*4, gl.Ptr(vertices), gl.DYNAMIC_DRAW)

	// Position attribute
	gl.VertexAttribPointer(0, 2, gl.FLOAT, false, 4*4, gl.PtrOffset(0))
	gl.EnableVertexAttribArray(0)

	// Texture coordinate attribute
	gl.VertexAttribPointer(1, 2, gl.FLOAT, false, 4*4, gl.PtrOffset(2*4))
	gl.EnableVertexAttribArray(1)

	return vao
}

// RenderTexture renders a texture at the specified screen coordinates with a specific palette
// texture: OpenGL texture handle to render
// x, y: screen coordinates (pixels from bottom-left corner)
// renderWidth, renderHeight: size to render the texture on screen
// paletteIndex: which palette to use (0 to numPalettes-1)
func RenderTexture(program, vao, texture uint32, x, y, renderWidth, renderHeight int, paletteIndex int) {
	// Calculate normalized device coordinates
	ndcX := (float32(x) * 2.0 / float32(width)) - 1.0
	ndcY := (float32(y) * 2.0 / float32(height)) - 1.0
	ndcWidth := float32(renderWidth) * 2.0 / float32(width)
	ndcHeight := float32(renderHeight) * 2.0 / float32(height)

	// Create transformation matrix for position and size
	vertices := []float32{
		// positions              // texture coords
		ndcX, ndcY, 0.0, 0.0,
		ndcX + ndcWidth, ndcY, 1.0, 0.0,
		ndcX + ndcWidth, ndcY + ndcHeight, 1.0, 1.0,

		ndcX, ndcY, 0.0, 0.0,
		ndcX + ndcWidth, ndcY + ndcHeight, 1.0, 1.0,
		ndcX, ndcY + ndcHeight, 0.0, 1.0,
	}

	// Update vertex buffer with new positions
	gl.BindVertexArray(vao)
	gl.BindBuffer(gl.ARRAY_BUFFER, vao) // Reuse the existing VBO
	gl.BufferData(gl.ARRAY_BUFFER, len(vertices)*4, gl.Ptr(vertices), gl.DYNAMIC_DRAW)

	// Set the palette index for this render
	currentPaletteLoc := gl.GetUniformLocation(program, gl.Str("currentPalette\x00"))
	gl.Uniform1i(currentPaletteLoc, int32(paletteIndex))

	// Bind the specific texture
	gl.ActiveTexture(gl.TEXTURE0)
	gl.BindTexture(gl.TEXTURE_2D, texture)

	// Render
	gl.DrawArrays(gl.TRIANGLES, 0, 6)
}

func keyCallback(window *glfw.Window, key glfw.Key, scancode int, action glfw.Action, mods glfw.ModifierKey) {
	if action == glfw.Press {
		switch key {
		case glfw.KeyEscape:
			window.SetShouldClose(true)
			break
		case glfw.KeyPageUp:
			currentPalette = (currentPalette - 1 + numPalettes) % numPalettes
			fmt.Printf("Switched to palette %d\n", currentPalette)
			break
		case glfw.KeyPageDown:
			currentPalette = (currentPalette + 1) % numPalettes
			fmt.Printf("Switched to palette %d\n", currentPalette)
			break
		default:

		}
	}
}
