package render3d

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"runtime"
	"sync"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// ErrInvalidDFGLUT is wrapped by errors returned when generating, sampling, or uploading a [DFGLUT].
var ErrInvalidDFGLUT = errors.New("render3d: invalid DFG LUT")

const (
	// DefaultDFGLUTSize is the default width and height in texels for [GenerateDFGLUT] (128x128, matching Filament's standard DFG table).
	DefaultDFGLUTSize = 128
	// DefaultDFGSamples is the default GGX Hammersley sample count per texel for [GenerateDFGLUT].
	DefaultDFGSamples = 256
	// DefaultDFGSheenSamples is the default Charlie sheen sample count per texel when [DFGLUTDesc.IncludeSheen] is enabled.
	DefaultDFGSheenSamples = 256

	maxDFGLUTSize     = 1024
	minDFGDenominator = 1e-4
)

// DFGLUTDesc configures [GenerateDFGLUT]. Zero-valued fields use defaults from [DefaultDFGLUTDesc].
type DFGLUTDesc struct {
	// Size is the width and height of the square LUT in texels (default 128, max 1024).
	Size int
	// Samples is the number of Hammersley importance samples per texel for GGX integration (default 256).
	Samples int
	// IncludeSheen populates the blue channel with the Charlie sheen directional albedo integral (Estevez & Kulla 2017).
	IncludeSheen bool
	// SheenSamples is the number of Hammersley samples per texel for the Charlie sheen channel when IncludeSheen is true (default 256).
	SheenSamples int
}

// DefaultDFGLUTDesc returns balanced defaults for [GenerateDFGLUT]: 128x128 texels, 256 GGX samples, with Charlie sheen enabled.
func DefaultDFGLUTDesc() DFGLUTDesc {
	return DFGLUTDesc{
		Size:         DefaultDFGLUTSize,
		Samples:      DefaultDFGSamples,
		IncludeSheen: true,
		SheenSamples: DefaultDFGSheenSamples,
	}
}

// DFGLUT stores a precomputed 2D split-sum multi-scattering GGX DFG lookup table (and optional Charlie sheen directional albedo in channel B), matching Filament's multiscatter DFG parameterization:
//   - U axis (X): nDotV in [0, 1], texel center (x + 0.5) / Size
//   - V axis (Y): perceptualRoughness in [0, 1], texel center (y + 0.5) / Size (alpha = perceptualRoughness^2)
//   - R (dfg.x): (4/N) * sum(Fc * V * NoL * VoH / NoH)
//   - G (dfg.y): (4/N) * sum(     V * NoL * VoH / NoH)
//   - B (dfg.z): Charlie sheen directional albedo (0 when generated without IncludeSheen)
//
// With these channels, single-scattering specular IBL reflectance is mix(dfg.x, dfg.y, f0),
// and Fdez-Agüera / Turquin multi-scattering energy compensation is:
//
//	energyCompensation = 1 + f0 * (1 / dfg.y - 1)
type DFGLUT struct {
	// Size is the width and height of the square LUT in texels.
	Size int
	// IncludeSheen reports whether the B channel contains the Charlie sheen integral.
	IncludeSheen bool
	// Data stores Size*Size*4 linear float32 RGBA texels in row-major order (y = 0 is perceptualRoughness near 0).
	Data []float32
}

// GenerateDFGLUT precomputes a deterministic multi-scattering GGX [DFGLUT] using Hammersley low-discrepancy importance sampling.
func GenerateDFGLUT(desc DFGLUTDesc) (*DFGLUT, error) {
	if desc.Size == 0 {
		desc.Size = DefaultDFGLUTSize
	}
	if desc.Size < 2 || desc.Size > maxDFGLUTSize {
		return nil, fmt.Errorf("%w: size %d out of range [2, %d]", ErrInvalidDFGLUT, desc.Size, maxDFGLUTSize)
	}
	if desc.Samples == 0 {
		desc.Samples = DefaultDFGSamples
	}
	if desc.Samples < 1 {
		return nil, fmt.Errorf("%w: samples %d must be positive", ErrInvalidDFGLUT, desc.Samples)
	}
	if desc.IncludeSheen {
		if desc.SheenSamples == 0 {
			desc.SheenSamples = DefaultDFGSheenSamples
		}
		if desc.SheenSamples < 1 {
			return nil, fmt.Errorf("%w: sheen samples %d must be positive", ErrInvalidDFGLUT, desc.SheenSamples)
		}
	}

	size := desc.Size
	data := make([]float32, size*size*4)
	invSize := 1.0 / float64(size)

	computeRow := func(y int) {
		perceptualRoughness := clamp64((float64(y)+0.5)*invSize, 0, 1)
		alpha := perceptualRoughness * perceptualRoughness
		if alpha < 1e-4 {
			alpha = 1e-4
		}
		rowOff := y * size * 4
		for x := 0; x < size; x++ {
			nDotV := clamp64((float64(x)+0.5)*invSize, 1e-4, 1)
			dx, dy := integrateDFGMultiscatter(nDotV, alpha, desc.Samples)
			var dz float64
			if desc.IncludeSheen {
				dz = integrateDFGCharlie(nDotV, math.Max(perceptualRoughness, float64(minSheenRoughness)), desc.SheenSamples)
			}
			idx := rowOff + x*4
			data[idx+0] = float32(dx)
			data[idx+1] = float32(dy)
			data[idx+2] = float32(dz)
			data[idx+3] = 1
		}
	}

	workers := runtime.GOMAXPROCS(0)
	if workers > 1 && size >= 16 {
		if workers > size {
			workers = size
		}
		var wg sync.WaitGroup
		wg.Add(workers)
		for w := 0; w < workers; w++ {
			y0 := w * size / workers
			y1 := (w + 1) * size / workers
			go func(lo, hi int) {
				defer wg.Done()
				for y := lo; y < hi; y++ {
					computeRow(y)
				}
			}(y0, y1)
		}
		wg.Wait()
	} else {
		for y := 0; y < size; y++ {
			computeRow(y)
		}
	}

	return &DFGLUT{
		Size:         size,
		IncludeSheen: desc.IncludeSheen,
		Data:         data,
	}, nil
}

// integrateDFGMultiscatter computes Filament's DFV_Multiscatter integral:
//
//	dfg.x = (4/N) * sum(Fc * V_SmithGGXCorrelated * NoL * VoH / NoH)
//	dfg.y = (4/N) * sum(     V_SmithGGXCorrelated * NoL * VoH / NoH)
func integrateDFGMultiscatter(nDotV, alpha float64, numSamples int) (float64, float64) {
	vx := math.Sqrt(math.Max(1-nDotV*nDotV, 0))
	vz := nDotV
	a2 := alpha * alpha
	var rx, ry float64

	for i := 0; i < numSamples; i++ {
		u1, u2 := hammersley2D(i, numSamples)
		phi := 2.0 * math.Pi * u1
		cosTheta2 := (1.0 - u2) / (1.0 + (a2-1.0)*u2)
		cosTheta := math.Sqrt(math.Max(cosTheta2, 0))
		sinTheta := math.Sqrt(math.Max(1.0-cosTheta2, 0))

		hx := math.Cos(phi) * sinTheta
		hz := cosTheta

		vDotH := clamp64(vx*hx+vz*hz, 0, 1)
		nDotL := clamp64(2.0*vDotH*hz-vz, 0, 1)
		nDotH := clamp64(hz, 0, 1)
		if nDotL > 0 && nDotH > 0 {
			lambdaV := nDotL * math.Sqrt((nDotV-a2*nDotV)*nDotV+a2)
			lambdaL := nDotV * math.Sqrt((nDotL-a2*nDotL)*nDotL+a2)
			vis := 0.5 / math.Max(lambdaV+lambdaL, 1e-7)
			v := vis * nDotL * (vDotH / nDotH)
			t := 1.0 - vDotH
			t2 := t * t
			fc := t2 * t2 * t
			rx += v * fc
			ry += v
		}
	}
	scale := 4.0 / float64(numSamples)
	return clamp64(rx*scale, 0, 1), clamp64(ry*scale, 0, 1)
}

// integrateDFGCharlie computes the Charlie sheen directional albedo integral (Estevez & Kulla 2017 / Filament DFV_Charlie_Uniform).
func integrateDFGCharlie(nDotV, perceptualRoughness float64, numSamples int) float64 {
	vx := math.Sqrt(math.Max(1-nDotV*nDotV, 0))
	vz := nDotV
	alpha := perceptualRoughness * perceptualRoughness
	if alpha < 1e-4 {
		alpha = 1e-4
	}
	invAlpha := 1.0 / alpha
	var acc float64

	for i := 0; i < numSamples; i++ {
		u1, u2 := hammersley2D(i, numSamples)
		phi := 2.0 * math.Pi * u1
		cosTheta := 1.0 - u2
		sinTheta := math.Sqrt(math.Max(1.0-cosTheta*cosTheta, 0))

		hx := math.Cos(phi) * sinTheta
		hz := cosTheta

		vDotH := clamp64(vx*hx+vz*hz, 0, 1)
		nDotL := clamp64(2.0*vDotH*hz-vz, 0, 1)
		nDotH := clamp64(hz, 0, 1)
		if nDotL > 0 {
			sin2h := math.Max(1.0-nDotH*nDotH, 1e-7)
			d := (2.0 + invAlpha) * math.Pow(sin2h, 0.5*invAlpha) / (2.0 * math.Pi)
			vis := 1.0 / math.Max(4.0*(nDotL+nDotV-nDotL*nDotV), 1e-4)
			// Uniform hemisphere pdf = 1 / (2*pi), Jacobian = 1 / (4*VoH), so weight = 2*pi * 4*VoH * D * V * NoL.
			acc += d * vis * nDotL * vDotH
		}
	}
	return clamp64(acc*(8.0*math.Pi/float64(numSamples)), 0, 1)
}

// Sample performs bilinear lookup in l at (nDotV, perceptualRoughness) with clamp-to-edge addressing, matching GPU FilterLinear + AddressClampToEdge sampling.
// Returns (dfg.x, dfg.y, sheenDFG). If l is nil or invalid, falls back to [DFGMultiscatterApprox] with [sheenAlbedo] in channel 2.
func (l *DFGLUT) Sample(nDotV, perceptualRoughness float32) [3]float32 {
	nv := clamp01(finiteOrZero(nDotV))
	pr := clamp01(finiteOrZero(perceptualRoughness))
	if l == nil || l.Size < 2 || len(l.Data) < l.Size*l.Size*4 {
		approx := DFGMultiscatterApprox(pr, nv)
		return [3]float32{approx[0], approx[1], sheenAlbedo(nv, pr)}
	}

	s := float64(l.Size)
	fx := float64(nv)*s - 0.5
	fy := float64(pr)*s - 0.5
	x0 := int(math.Floor(fx))
	y0 := int(math.Floor(fy))
	tx := fx - float64(x0)
	ty := fy - float64(y0)

	clampIdx := func(i int) int {
		if i < 0 {
			return 0
		}
		if i >= l.Size {
			return l.Size - 1
		}
		return i
	}
	cx0, cx1 := clampIdx(x0), clampIdx(x0+1)
	cy0, cy1 := clampIdx(y0), clampIdx(y0+1)

	i00 := (cy0*l.Size + cx0) * 4
	i10 := (cy0*l.Size + cx1) * 4
	i01 := (cy1*l.Size + cx0) * 4
	i11 := (cy1*l.Size + cx1) * 4

	bilerp := func(ch int) float32 {
		v00 := float64(l.Data[i00+ch])
		v10 := float64(l.Data[i10+ch])
		v01 := float64(l.Data[i01+ch])
		v11 := float64(l.Data[i11+ch])
		top := v00 + (v10-v00)*tx
		bot := v01 + (v11-v01)*tx
		return float32(top + (bot-top)*ty)
	}
	return [3]float32{bilerp(0), bilerp(1), bilerp(2)}
}

// PixelsRGBA16Float packs l into little-endian IEEE 754 binary16 RGBA bytes (8 bytes per texel) for [gpu.FormatRGBA16Float] texture upload.
func (l *DFGLUT) PixelsRGBA16Float() ([]byte, error) {
	if l == nil || l.Size < 2 || len(l.Data) < l.Size*l.Size*4 {
		return nil, fmt.Errorf("%w: empty or malformed DFG LUT", ErrInvalidDFGLUT)
	}
	n := l.Size * l.Size * 4
	out := make([]byte, n*2)
	for i := 0; i < n; i++ {
		binary.LittleEndian.PutUint16(out[i*2:], float32ToFloat16(l.Data[i]))
	}
	return out, nil
}

// GPUDFGLUT holds an uploaded [DFGLUT] texture and linear-clamp sampler on a [*gpu.Device].
type GPUDFGLUT struct {
	owner   *core.Scope
	tex     *GPUTexture
	sampler *GPUSampler
	size    int
}

// UploadDFGLUT uploads lut as a [gpu.FormatRGBA16Float] texture with a linear clamp-to-edge sampler owned by cx.
func UploadDFGLUT(cx *core.Scope, dev *gpu.Device, lut *DFGLUT) (*GPUDFGLUT, error) {
	if dev == nil {
		return nil, gpu.Error{Code: gpu.ErrDeviceLost, Message: "render3d: nil device"}
	}
	bytes16, err := lut.PixelsRGBA16Float()
	if err != nil {
		return nil, err
	}
	owner := childScope(cx)
	pb := PixelBuffer{
		Width:  lut.Size,
		Height: lut.Size,
		Stride: lut.Size * 8,
		Format: gpu.FormatRGBA16Float,
		Pixels: bytes16,
	}
	tex, err := UploadTexturePixels(owner, dev, pb, TextureUpload{
		Label: "render3d.dfg_lut",
	})
	if err != nil {
		disposeScope(owner)
		return nil, err
	}
	samp, err := NewGPUSampler(owner, dev, SamplerLinearClamp())
	if err != nil {
		disposeScope(owner)
		return nil, err
	}
	return &GPUDFGLUT{
		owner:   owner,
		tex:     tex,
		sampler: samp,
		size:    lut.Size,
	}, nil
}

// Texture returns the underlying [GPUTexture] holding the RGBA16Float DFG LUT.
func (g *GPUDFGLUT) Texture() *GPUTexture {
	if g == nil {
		return nil
	}
	return g.tex
}

// Sampler returns the linear clamp-to-edge [GPUSampler] paired with the LUT.
func (g *GPUDFGLUT) Sampler() *GPUSampler {
	if g == nil {
		return nil
	}
	return g.sampler
}

// Size returns the width/height of the LUT in texels.
func (g *GPUDFGLUT) Size() int {
	if g == nil {
		return 0
	}
	return g.size
}

// Valid reports whether g owns a live texture and sampler.
func (g *GPUDFGLUT) Valid() bool {
	return g != nil && g.tex != nil && g.tex.Valid() && g.sampler != nil && g.sampler.Valid()
}

// Close releases g's GPU resources. Calling Close more than once is a no-op.
func (g *GPUDFGLUT) Close() error {
	if g == nil {
		return nil
	}
	disposeScope(g.owner)
	g.owner = nil
	g.tex = nil
	g.sampler = nil
	return nil
}

// DFGMultiscatterApprox evaluates a texture-free analytical approximation of Filament's multi-scattering DFG pair (dfg.x, dfg.y) from Karis (2014)'s split-sum fit:
//
//	dfg.x = bias         (Fc * V integral)
//	dfg.y = scale + bias (total single-scatter directional albedo E(NoV, roughness))
//
// Because mix(dfg.x, dfg.y, f0) == f0*(dfg.y - dfg.x) + dfg.x == f0*scale + bias, this representation plugs directly into [SpecularDFG], [EnergyCompensation], and [SpecularDFGMultiScatter] identically to [DFGLUT.Sample], matching dfg_multiscatter_approx in [MultiScatterWGSL].
func DFGMultiscatterApprox(perceptualRoughness, nDotV float32) [2]float32 {
	r := float64(clamp01(finiteOrZero(perceptualRoughness)))
	nov := float64(clamp01(finiteOrZero(nDotV)))
	rx := -r + 1.0
	ry := -0.0275*r + 0.0425
	rz := -0.572*r + 1.04
	rw := 0.022*r - 0.04
	a004 := math.Min(rx*rx, math.Exp2(-9.28*nov))*rx + ry
	scale := -1.04*a004 + rz
	bias := 1.04*a004 + rw
	dfgX := clamp64(bias, 0, 1)
	dfgY := clamp64(scale+bias, minDFGDenominator, 1)
	return [2]float32{float32(dfgX), float32(dfgY)}
}

// EnergyCompensation computes the Fdez-Agüera / Turquin / Filament multi-scattering energy compensation factor for base reflectance f0 and single-scattering directional albedo dfgY:
//
//	1 + f0 * (1 / max(dfgY, 1e-4) - 1)
//
// Multiplying the single-scattering GGX specular BRDF (both direct and IBL) by this factor restores the energy lost to multiple microfacet bounces on rough conductors and dielectrics. Matches pbr_energy_compensation in [MultiScatterWGSL].
func EnergyCompensation(f0 math3d.Vec3, dfgY float32) math3d.Vec3 {
	y := clampRange(finiteOrZero(dfgY), minDFGDenominator, 1)
	invMinusOne := 1.0/y - 1.0
	return math3d.Vec3{
		X: 1 + sanitizeNonNegativeFinite(f0.X)*invMinusOne,
		Y: 1 + sanitizeNonNegativeFinite(f0.Y)*invMinusOne,
		Z: 1 + sanitizeNonNegativeFinite(f0.Z)*invMinusOne,
	}
}

// SpecularDFG evaluates single-scattering split-sum specular reflectance mix(dfg.x, dfg.y, f0) from a multi-scattering DFG pair (dfg.x, dfg.y), matching pbr_specular_dfg in [MultiScatterWGSL].
func SpecularDFG(f0 math3d.Vec3, dfg [2]float32) math3d.Vec3 {
	dx := clamp01(finiteOrZero(dfg[0]))
	dy := clamp01(finiteOrZero(dfg[1]))
	diff := dy - dx
	return math3d.Vec3{
		X: dx + sanitizeNonNegativeFinite(f0.X)*diff,
		Y: dx + sanitizeNonNegativeFinite(f0.Y)*diff,
		Z: dx + sanitizeNonNegativeFinite(f0.Z)*diff,
	}
}

// SpecularDFGMultiScatter evaluates the energy-compensated multi-scattering specular IBL weight:
//
//	mix(dfg.x, dfg.y, f0) * (1 + f0 * (1 / max(dfg.y, 1e-4) - 1))
//
// For a white conductor (f0 = (1, 1, 1)), the result is identically (1, 1, 1) at all roughnesses and view angles, satisfying the white furnace test. Matches pbr_specular_dfg_multiscatter in [MultiScatterWGSL].
func SpecularDFGMultiScatter(f0 math3d.Vec3, dfg [2]float32) math3d.Vec3 {
	e := SpecularDFG(f0, dfg)
	comp := EnergyCompensation(f0, dfg[1])
	return math3d.Vec3{
		X: e.X * comp.X,
		Y: e.Y * comp.Y,
		Z: e.Z * comp.Z,
	}
}

// EvaluateIBLMultiScatter evaluates CPU reference image-based lighting with Filament-style multi-scattering energy compensation and optional retroreflection (KHR_materials_retroreflection).
//
// When dfgLUT is nil, [DFGMultiscatterApprox] provides the texture-free analytical DFG fallback. Diffuse IBL is attenuated by (1 - E) where E = SpecularDFG(f0, dfg), and specular IBL is weighted by E * EnergyCompensation(f0, dfg.y). When retroreflection > 0, the specular prefilter lookup blends from reflect(-v, n) toward v (retro-reflected back along the view ray).
func EvaluateIBLMultiScatter(
	sh IrradianceSH,
	prefilter *Cubemap,
	dfgLUT *DFGLUT,
	intensity float32,
	normal, viewDir math3d.Vec3,
	baseColor [3]float32,
	metallic, roughness, ao, retroreflection float32,
) [3]float32 {
	var samplePrefilter func(dir math3d.Vec3, r float32) [3]float32
	if prefilter != nil {
		maxLOD := float32(max(prefilter.MipLevels()-1, 0))
		samplePrefilter = func(dir math3d.Vec3, r float32) [3]float32 {
			return prefilter.SampleLOD(dir, r*maxLOD)
		}
	}
	return evaluateIBLMultiScatterCore(sh, samplePrefilter, dfgLUT, intensity, normal, viewDir, baseColor, metallic, roughness, ao, retroreflection)
}

// EvaluateIBLHDRMultiScatter evaluates CPU reference HDR image-based lighting with Filament-style multi-scattering energy compensation and optional retroreflection using a floating-point [HDRCubemap].
func EvaluateIBLHDRMultiScatter(
	sh IrradianceSH,
	prefilter *HDRCubemap,
	dfgLUT *DFGLUT,
	intensity float32,
	normal, viewDir math3d.Vec3,
	baseColor [3]float32,
	metallic, roughness, ao, retroreflection float32,
) [3]float32 {
	var samplePrefilter func(dir math3d.Vec3, r float32) [3]float32
	if prefilter != nil {
		maxLOD := float32(max(prefilter.MipLevels()-1, 0))
		samplePrefilter = func(dir math3d.Vec3, r float32) [3]float32 {
			return prefilter.SampleLOD(dir, r*maxLOD)
		}
	}
	return evaluateIBLMultiScatterCore(sh, samplePrefilter, dfgLUT, intensity, normal, viewDir, baseColor, metallic, roughness, ao, retroreflection)
}

func evaluateIBLMultiScatterCore(
	sh IrradianceSH,
	samplePrefilter func(dir math3d.Vec3, r float32) [3]float32,
	dfgLUT *DFGLUT,
	intensity float32,
	normal, viewDir math3d.Vec3,
	baseColor [3]float32,
	metallic, roughness, ao, retroreflection float32,
) [3]float32 {
	metallic = finiteOrZero(metallic)
	roughness = finiteOrZero(roughness)
	ao = finiteOrZero(ao)
	intensity = max(finiteOrZero(intensity), 0)
	retro := clamp01(finiteOrZero(retroreflection))

	n := normal.Norm()
	v := viewDir.Norm()
	m := clamp01(metallic)
	rough := clamp01(roughness)
	nDotV := max(n.Dot(v), float32(1e-4))
	f0 := math3d.Vec3{
		X: 0.04 + (baseColor[0]-0.04)*m,
		Y: 0.04 + (baseColor[1]-0.04)*m,
		Z: 0.04 + (baseColor[2]-0.04)*m,
	}

	var dfg [2]float32
	if dfgLUT != nil {
		s := dfgLUT.Sample(nDotV, rough)
		dfg = [2]float32{s[0], s[1]}
	} else {
		dfg = DFGMultiscatterApprox(rough, nDotV)
	}
	e := SpecularDFG(f0, dfg)
	specWeight := SpecularDFGMultiScatter(f0, dfg)

	irr := sh.Evaluate(n)
	const invPi = float32(1.0 / math.Pi)
	diffuse := [3]float32{
		(1 - m) * (1 - e.X) * baseColor[0] * irr[0] * invPi,
		(1 - m) * (1 - e.Y) * baseColor[1] * irr[1] * invPi,
		(1 - m) * (1 - e.Z) * baseColor[2] * irr[2] * invPi,
	}

	var specular [3]float32
	if samplePrefilter != nil {
		rDir := n.Scale(2 * n.Dot(v)).Sub(v)
		pref := samplePrefilter(rDir, rough)
		specStd := [3]float32{
			pref[0] * specWeight.X,
			pref[1] * specWeight.Y,
			pref[2] * specWeight.Z,
		}
		if retro > 0 {
			prefRetro := samplePrefilter(v, rough)
			specRetro := [3]float32{
				prefRetro[0] * specWeight.X,
				prefRetro[1] * specWeight.Y,
				prefRetro[2] * specWeight.Z,
			}
			specular = [3]float32{
				specStd[0] + (specRetro[0]-specStd[0])*retro,
				specStd[1] + (specRetro[1]-specStd[1])*retro,
				specStd[2] + (specRetro[2]-specStd[2])*retro,
			}
		} else {
			specular = specStd
		}
	}

	scale := ao * intensity
	return [3]float32{
		(diffuse[0] + specular[0]) * scale,
		(diffuse[1] + specular[1]) * scale,
		(diffuse[2] + specular[2]) * scale,
	}
}

// MultiScatterWGSL provides binding-independent WGSL functions for Filament-style multi-scattering energy compensation and retroreflection:
//   - dfg_multiscatter_approx(perceptual_roughness, ndotv) -> vec2<f32>
//   - pbr_energy_compensation(f0, dfg_y) -> vec3<f32>
//   - pbr_specular_dfg(f0, dfg) -> vec3<f32>
//   - pbr_specular_dfg_multiscatter(f0, dfg) -> vec3<f32>
//   - pbr_retro_half_vector(n, v, l) -> vec3<f32>
//   - pbr_brdf_multiscatter(n, v, l, base_color, metallic, roughness, retroreflection) -> vec3<f32>
const MultiScatterWGSL = `fn dfg_multiscatter_approx(perceptual_roughness: f32, ndotv: f32) -> vec2<f32> {
	let r = clamp(perceptual_roughness, 0.0, 1.0);
	let nov = clamp(ndotv, 0.0, 1.0);
	let rx = -r + 1.0;
	let ry = -0.0275 * r + 0.0425;
	let rz = -0.572 * r + 1.04;
	let rw = 0.022 * r - 0.04;
	let a004 = min(rx * rx, exp2(-9.28 * nov)) * rx + ry;
	let scale = -1.04 * a004 + rz;
	let bias = 1.04 * a004 + rw;
	return vec2<f32>(clamp(bias, 0.0, 1.0), clamp(scale + bias, 1e-4, 1.0));
}

fn pbr_energy_compensation(f0: vec3<f32>, dfg_y: f32) -> vec3<f32> {
	let y = clamp(dfg_y, 1e-4, 1.0);
	return vec3<f32>(1.0, 1.0, 1.0) + f0 * (1.0 / y - 1.0);
}

fn pbr_specular_dfg(f0: vec3<f32>, dfg: vec2<f32>) -> vec3<f32> {
	return mix(vec3<f32>(dfg.x), vec3<f32>(dfg.y), f0);
}

fn pbr_specular_dfg_multiscatter(f0: vec3<f32>, dfg: vec2<f32>) -> vec3<f32> {
	return pbr_specular_dfg(f0, dfg) * pbr_energy_compensation(f0, dfg.y);
}

fn pbr_ggx_spec_lobe(n: vec3<f32>, v: vec3<f32>, l: vec3<f32>, f0: vec3<f32>, a2: f32, ndotv: f32, ndotl: f32) -> vec3<f32> {
	let h_raw = v + l;
	let h_len2 = dot(h_raw, h_raw);
	if (h_len2 <= 1e-8) {
		return vec3<f32>(0.0, 0.0, 0.0);
	}
	let pi = 3.14159265;
	let h = h_raw / sqrt(h_len2);
	let ndoth = max(dot(n, h), 0.0);
	let vdoth = max(dot(v, h), 0.0);
	let denom = ndoth * ndoth * (a2 - 1.0) + 1.0;
	let d = a2 / (pi * denom * denom);
	let gv = ndotl * sqrt(ndotv * ndotv * (1.0 - a2) + a2);
	let gl = ndotv * sqrt(ndotl * ndotl * (1.0 - a2) + a2);
	let vis = 0.5 / max(gv + gl, 1e-6);
	let t = clamp(1.0 - vdoth, 0.0, 1.0);
	let t2 = t * t;
	let f = f0 + (vec3<f32>(1.0, 1.0, 1.0) - f0) * (t2 * t2 * t);
	return d * vis * f;
}

fn pbr_brdf_multiscatter(n: vec3<f32>, v: vec3<f32>, l: vec3<f32>, base_color: vec3<f32>, metallic: f32, roughness: f32, retroreflection: f32) -> vec3<f32> {
	let ndotl = dot(n, l);
	if (ndotl <= 0.0) {
		return vec3<f32>(0.0, 0.0, 0.0);
	}
	let ndotv = max(dot(n, v), 1e-4);
	let m = clamp(metallic, 0.0, 1.0);
	let r = clamp(roughness, 0.045, 1.0);
	let a = r * r;
	let a2 = a * a;
	let pi = 3.14159265;
	let f0 = mix(vec3<f32>(0.04, 0.04, 0.04), base_color, m);
	let h_raw = v + l;
	let h_len2 = dot(h_raw, h_raw);
	if (h_len2 <= 1e-8) {
		return (vec3<f32>(1.0, 1.0, 1.0) - f0) * (1.0 - m) * base_color / pi;
	}
	let h = h_raw / sqrt(h_len2);
	let vdoth = max(dot(v, h), 0.0);
	let t = clamp(1.0 - vdoth, 0.0, 1.0);
	let t2 = t * t;
	let f = f0 + (vec3<f32>(1.0, 1.0, 1.0) - f0) * (t2 * t2 * t);

	var spec = pbr_ggx_spec_lobe(n, v, l, f0, a2, ndotv, ndotl);
	let retro = clamp(retroreflection, 0.0, 1.0);
	if (retro > 0.0) {
		let r_view = reflect(-v, n);
		let spec_retro = pbr_ggx_spec_lobe(n, r_view, l, f0, a2, ndotv, ndotl);
		spec = mix(spec, spec_retro, retro);
	}
	let dfg = dfg_multiscatter_approx(r, ndotv);
	spec = spec * pbr_energy_compensation(f0, dfg.y);

	let diff = (vec3<f32>(1.0, 1.0, 1.0) - f) * (1.0 - m) * base_color / pi;
	return diff + spec;
}
`

// DFGLUTBindingsWGSLForGroup returns a WGSL snippet declaring the precomputed [DFGLUT] texture and sampler bindings at the specified group and binding indices along with sample_dfg_lut(ndotv, perceptual_roughness) -> vec3<f32>.
func DFGLUTBindingsWGSLForGroup(group, texBinding, samplerBinding uint32) string {
	return fmt.Sprintf(`@group(%d) @binding(%d) var dfg_lut_tex: texture_2d<f32>;
@group(%d) @binding(%d) var dfg_lut_sampler: sampler;

fn sample_dfg_lut(ndotv: f32, perceptual_roughness: f32) -> vec3<f32> {
	return textureSampleLevel(dfg_lut_tex, dfg_lut_sampler, vec2<f32>(clamp(ndotv, 0.0, 1.0), clamp(perceptual_roughness, 0.0, 1.0)), 0.0).rgb;
}
`, group, texBinding, group, samplerBinding)
}
