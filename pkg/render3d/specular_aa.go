package render3d

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

// ErrInvalidSpecularAA is wrapped by errors returned when validating [SpecularAAOptions] or prefiltering roughness maps.
var ErrInvalidSpecularAA = errors.New("render3d: invalid specular AA configuration")

const (
	// DefaultSpecularAAVariance is the default screen-space filter variance for geometric specular anti-aliasing (matching Filament's 0.15 default).
	DefaultSpecularAAVariance float32 = 0.15
	// DefaultSpecularAAThreshold is the default clamping threshold that suppresses over-roughing from screen-space normal derivative estimation errors (matching Filament's 0.2 default).
	DefaultSpecularAAThreshold float32 = 0.2
)

// SpecularAAOptions configures Tokuyoshi & Kaplanyan (2019) geometric specular anti-aliasing as used in Filament's forward renderer.
//
// Zero values for Variance and Threshold stay at 0 (no filtering) unless populated via [DefaultSpecularAAOptions]; a zero DerivativesScale defaults to {1, 1}.
type SpecularAAOptions struct {
	// Variance controls the screen-space normal-derivative filter kernel width in [0, 1] (recommended default 0.15).
	Variance float32
	// Threshold caps the maximum squared-roughness increment in [0, 1] to prevent estimation blow-ups on sharp silhouette edges (recommended default 0.2).
	Threshold float32
	// DerivativesScale corrects screen-space derivatives when rendering at a scaled resolution (e.g. dynamic resolution); zero components default to 1.
	DerivativesScale [2]float32
}

// DefaultSpecularAAOptions returns Filament's recommended geometric specular anti-aliasing settings (Variance 0.15, Threshold 0.2, DerivativesScale {1, 1}).
func DefaultSpecularAAOptions() SpecularAAOptions {
	return SpecularAAOptions{
		Variance:         DefaultSpecularAAVariance,
		Threshold:        DefaultSpecularAAThreshold,
		DerivativesScale: [2]float32{1, 1},
	}
}

// Normalized returns a copy of o with Variance and Threshold clamped to [0, 1] (non-finite values become 0) and non-positive or non-finite DerivativesScale components reset to 1.
func (o SpecularAAOptions) Normalized() SpecularAAOptions {
	o.Variance = clamp01(finiteOrZero(o.Variance))
	o.Threshold = clamp01(finiteOrZero(o.Threshold))
	if !finite(o.DerivativesScale[0]) || o.DerivativesScale[0] <= 0 {
		o.DerivativesScale[0] = 1
	}
	if !finite(o.DerivativesScale[1]) || o.DerivativesScale[1] <= 0 {
		o.DerivativesScale[1] = 1
	}
	return o
}

// ComputeKernelRoughness evaluates the squared-roughness filter kernel increment from screen-space world-normal derivatives du = dN/dx and dv = dN/dy, matching Filament's computeKernelRoughness and specular_aa_kernel_roughness in [SpecularAAWGSL]:
//
//	variance = Variance * (|du|^2 * scaleX^2 + |dv|^2 * scaleY^2)
//	kernelRoughness = min(2 * variance, Threshold)
func ComputeKernelRoughness(du, dv math3d.Vec3, opts SpecularAAOptions) float32 {
	n := opts.Normalized()
	if n.Variance <= 0 || n.Threshold <= 0 {
		return 0
	}
	du2 := float64(du.LenSq())
	dv2 := float64(dv.LenSq())
	if math.IsNaN(du2) || math.IsInf(du2, 0) {
		du2 = 0
	}
	if math.IsNaN(dv2) || math.IsInf(dv2, 0) {
		dv2 = 0
	}
	sx := float64(n.DerivativesScale[0])
	sy := float64(n.DerivativesScale[1])
	v := float64(n.Variance) * (du2*sx*sx + dv2*sy*sy)
	kr := math.Min(2.0*v, float64(n.Threshold))
	if kr < 0 || math.IsNaN(kr) {
		return 0
	}
	return float32(kr)
}

// FilterRoughnessSpecularAA widens perceptualRoughness by kernelRoughness in linear-roughness-squared space (Tokuyoshi & Kaplanyan 2019), matching Filament's normalFiltering and specular_aa_filter_roughness in [SpecularAAWGSL]:
//
//	alpha = perceptualRoughness^2
//	alphaFiltered = sqrt(clamp(alpha^2 + kernelRoughness, 0, 1))
//	perceptualRoughnessFiltered = sqrt(alphaFiltered)
//
// The output is always >= perceptualRoughness (for finite inputs in [0, 1]) and <= 1.
func FilterRoughnessSpecularAA(perceptualRoughness, kernelRoughness float32) float32 {
	pr := clamp01(finiteOrZero(perceptualRoughness))
	kr := max(finiteOrZero(kernelRoughness), 0)
	if kr <= 0 {
		return pr
	}
	alpha := float64(pr) * float64(pr)
	sqAlpha := clamp64(alpha*alpha+float64(kr), 0, 1)
	return float32(math.Sqrt(math.Sqrt(sqAlpha)))
}

// SpecularAAWGSL provides binding-independent WGSL functions for Tokuyoshi & Kaplanyan (2019) geometric specular anti-aliasing matching [ComputeKernelRoughness] and [FilterRoughnessSpecularAA]:
//   - specular_aa_kernel_roughness(world_normal, variance, threshold, deriv_scale) -> f32
//   - specular_aa_filter_roughness(perceptual_roughness, kernel_roughness) -> f32
const SpecularAAWGSL = `fn specular_aa_kernel_roughness(world_normal: vec3<f32>, variance: f32, threshold: f32, deriv_scale: vec2<f32>) -> f32 {
	let du = dpdx(world_normal);
	let dv = dpdy(world_normal);
	let scale2 = deriv_scale * deriv_scale;
	let v = clamp(variance, 0.0, 1.0) * dot(vec2<f32>(dot(du, du), dot(dv, dv)), scale2);
	return min(2.0 * v, clamp(threshold, 0.0, 1.0));
}

fn specular_aa_filter_roughness(perceptual_roughness: f32, kernel_roughness: f32) -> f32 {
	let pr = clamp(perceptual_roughness, 0.0, 1.0);
	let alpha = pr * pr;
	let sq_alpha = clamp(alpha * alpha + max(kernel_roughness, 0.0), 0.0, 1.0);
	return sqrt(sqrt(sq_alpha));
}
`

// RoughnessPrefilterOptions configures [PrefilterRoughnessMipChain] (Karis 2018 vMF normal-map variance prefiltering, matching Filament's roughness-prefilter tool).
type RoughnessPrefilterOptions struct {
	// Threshold caps the maximum variance contribution (min(2*variance, Threshold^2)); zero defaults to [DefaultSpecularAAThreshold] (0.2).
	Threshold float32
	// Channel selects which channel of roughnessMap holds roughness (0=R, 1=G [glTF metallicRoughness default], 2=B, 3=A). Ignored when roughnessMap is nil.
	Channel int
}

// PrefilterRoughnessMipChain generates a mipmap chain of perceptual roughness maps prefiltered against the tangent-space normalMap using the von Mises-Fisher (vMF) normal-distribution variance solver (Karis 2018 / Filament roughness-prefilter).
//
// Level 0 preserves the base roughness (from roughnessMap's selected channel, or constant baseRoughness in [0, 1] when roughnessMap is nil). Each subsequent mip level k >= 1 averages the 2^k x 2^k footprint of unit tangent-space normals in normalMap, estimates vMF concentration kappa = (3r - r^3)/(1 - r^2) and variance = 0.25 / kappa, and increases perceptual roughness so distant mip levels do not lose specular energy or shimmer.
//
// Each returned *image.NRGBA stores the prefiltered perceptual roughness in R, G, and B (with A = 255).
func PrefilterRoughnessMipChain(normalMap image.Image, roughnessMap image.Image, baseRoughness float32, opts RoughnessPrefilterOptions) ([]*image.NRGBA, error) {
	if normalMap == nil {
		return nil, fmt.Errorf("%w: nil normal map", ErrInvalidSpecularAA)
	}
	nb := normalMap.Bounds()
	nw, nh := nb.Dx(), nb.Dy()
	if nw <= 0 || nh <= 0 {
		return nil, fmt.Errorf("%w: empty normal map (%dx%d)", ErrInvalidSpecularAA, nw, nh)
	}
	if opts.Channel < 0 || opts.Channel > 3 {
		return nil, fmt.Errorf("%w: invalid roughness channel %d (must be 0..3)", ErrInvalidSpecularAA, opts.Channel)
	}
	threshold := opts.Threshold
	if !finite(threshold) || threshold <= 0 {
		threshold = DefaultSpecularAAThreshold
	}
	threshold = clamp01(threshold)
	baseR := clamp01(finiteOrZero(baseRoughness))

	// Decode tangent-space unit normals once into a flat slice.
	normals := make([][3]float64, nw*nh)
	for y := 0; y < nh; y++ {
		for x := 0; x < nw; x++ {
			r16, g16, b16, _ := normalMap.At(nb.Min.X+x, nb.Min.Y+y).RGBA()
			nx := (float64(r16)/65535.0)*2.0 - 1.0
			ny := (float64(g16)/65535.0)*2.0 - 1.0
			nz := (float64(b16)/65535.0)*2.0 - 1.0
			l := math.Sqrt(nx*nx + ny*ny + nz*nz)
			if l > 1e-8 {
				nx /= l
				ny /= l
				nz /= l
			} else {
				nx, ny, nz = 0, 0, 1
			}
			normals[y*nw+x] = [3]float64{nx, ny, nz}
		}
	}

	// Determine base dimensions (largest of normalMap and roughnessMap).
	outW, outH := nw, nh
	var rb image.Rectangle
	var rw, rh int
	if roughnessMap != nil {
		rb = roughnessMap.Bounds()
		rw, rh = rb.Dx(), rb.Dy()
		if rw <= 0 || rh <= 0 {
			return nil, fmt.Errorf("%w: empty roughness map (%dx%d)", ErrInvalidSpecularAA, rw, rh)
		}
		if rw > outW {
			outW = rw
		}
		if rh > outH {
			outH = rh
		}
	}

	// Build base perceptual roughness buffer at (outW, outH).
	baseBuf := make([]float64, outW*outH)
	if roughnessMap == nil {
		for i := range baseBuf {
			baseBuf[i] = float64(baseR)
		}
	} else {
		for y := 0; y < outH; y++ {
			sy := y * rh / outH
			for x := 0; x < outW; x++ {
				sx := x * rw / outW
				r16, g16, b16, a16 := roughnessMap.At(rb.Min.X+sx, rb.Min.Y+sy).RGBA()
				var c16 uint32
				switch opts.Channel {
				case 0:
					c16 = r16
				case 1:
					c16 = g16
				case 2:
					c16 = b16
				default:
					c16 = a16
				}
				baseBuf[y*outW+x] = float64(c16) / 65535.0
			}
		}
	}

	// Compute mip count: floor(log2(max(outW, outH))) + 1.
	maxDim := max(outW, outH)
	mipCount := 1
	for d := maxDim; d > 1; d >>= 1 {
		mipCount++
	}

	mips := make([]*image.NRGBA, mipCount)
	prevRough := baseBuf
	prevW, prevH := outW, outH
	thresh2 := float64(threshold) * float64(threshold)

	for level := 0; level < mipCount; level++ {
		w := max(outW>>level, 1)
		h := max(outH>>level, 1)
		curRough := make([]float64, w*h)

		if level == 0 {
			copy(curRough, prevRough)
		} else {
			// Box-downsample base roughness from previous level (in linear alpha^2 or perceptual roughness)
			// and combine with the vMF normal variance over the 2^level footprint in normalMap.
			footX := max(nw/w, 1)
			footY := max(nh/h, 1)
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					// Average perceptual roughness from the 2x2 parent texels.
					var rSum float64
					var rCount int
					for dy := 0; dy < 2; dy++ {
						py := y*2 + dy
						if py >= prevH {
							continue
						}
						for dx := 0; dx < 2; dx++ {
							px := x*2 + dx
							if px >= prevW {
								continue
							}
							rSum += prevRough[py*prevW+px]
							rCount++
						}
					}
					pr := rSum / float64(max(rCount, 1))

					// Average unit normals over the normal-map footprint for this mip texel.
					nx0 := x * nw / w
					ny0 := y * nh / h
					nx1 := min(max((x+1)*nw/w, nx0+footX), nw)
					ny1 := min(max((y+1)*nh/h, ny0+footY), nh)
					var avgX, avgY, avgZ float64
					var nCount int
					for ny := ny0; ny < ny1; ny++ {
						row := ny * nw
						for nx := nx0; nx < nx1; nx++ {
							nv := normals[row+nx]
							avgX += nv[0]
							avgY += nv[1]
							avgZ += nv[2]
							nCount++
						}
					}
					var variance float64
					if nCount > 0 {
						invN := 1.0 / float64(nCount)
						avgX *= invN
						avgY *= invN
						avgZ *= invN
						rLen := math.Sqrt(avgX*avgX + avgY*avgY + avgZ*avgZ)
						if rLen < 0.999999 {
							if rLen < 1e-6 {
								variance = thresh2
							} else {
								r2 := rLen * rLen
								kappa := (3.0*rLen - rLen*r2) / (1.0 - r2)
								variance = 0.25 / kappa
							}
						}
					}
					// Convert perceptual roughness -> alpha = pr^2, apply Karis 2018 vMF variance,
					// and convert back to perceptual roughness.
					alpha := pr * pr
					alphaFiltered := math.Sqrt(clamp64(alpha*alpha+math.Min(2.0*variance, thresh2), 0, 1))
					curRough[y*w+x] = clamp64(math.Sqrt(alphaFiltered), 0, 1)
				}
			}
		}

		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				v := uint8(math.Round(clamp64(curRough[y*w+x], 0, 1) * 255.0))
				img.SetNRGBA(x, y, color.NRGBA{R: v, G: v, B: v, A: 255})
			}
		}
		mips[level] = img
		prevRough = curRough
		prevW, prevH = w, h
	}

	return mips, nil
}
