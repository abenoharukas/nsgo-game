package render3d

import (
	"errors"
	"fmt"
	"math"
)

// ErrInvalidPhotometry is wrapped by errors returned when validating [PhysicalCameraExposure] or photometric light parameters.
var ErrInvalidPhotometry = errors.New("render3d: invalid photometric parameters")

const (
	// LuminousEfficacyMax is the photopic maximum luminous efficacy of radiation (683 lm/W at 555 nm), used by [LumensFromWatts].
	LuminousEfficacyMax float32 = 683.0

	// Typical luminous efficiencies (fraction of electrical watts converted to visible light relative to 683 lm/W), matching Filament's LightManager documentation.
	EfficiencyIncandescent float32 = 0.022
	EfficiencyHalogen      float32 = 0.035
	EfficiencyFluorescent  float32 = 0.09
	EfficiencyLED          float32 = 0.14

	// Calibration constants matching ISO 2720 / Filament Exposure.cpp:
	//   K = 12.5 cd*s/m^2 (reflected light meter), C = 250 lux*s (flat incident meter), q = 0.65 (lens attenuation -> 78 / (100 * 0.65) = 1.2).
	photometryReflectedK   = 12.5
	photometryIncidentC    = 250.0
	photometrySaturationL0 = 1.2
)

// LightUnit identifies the physical photometric unit of a light's intensity.
type LightUnit uint8

const (
	// LightUnitUnitless denotes an artistic/legacy intensity multiplier without physical units.
	LightUnitUnitless LightUnit = iota
	// LightUnitLux denotes illuminance in lm/m^2 (physical unit for directional lights; midday sun ~100,000 lux).
	LightUnitLux
	// LightUnitLumen denotes luminous power in lm (physical unit for point, spot, and area lights; 60W incandescent ~800 lm).
	LightUnitLumen
	// LightUnitCandela denotes luminous intensity in cd = lm/sr (physical unit for point and spot lights).
	LightUnitCandela
	// LightUnitNit denotes luminance in cd/m^2 (physical unit for emissive surfaces and area lights).
	LightUnitNit
)

// String returns the canonical unit label ("unitless", "lux", "lumen", "candela", "nit", or "unknown").
func (u LightUnit) String() string {
	switch u {
	case LightUnitUnitless:
		return "unitless"
	case LightUnitLux:
		return "lux"
	case LightUnitLumen:
		return "lumen"
	case LightUnitCandela:
		return "candela"
	case LightUnitNit:
		return "nit"
	default:
		return "unknown"
	}
}

// PhysicalCameraExposure models a physical camera's exposure triangle (aperture, shutter speed, ISO sensitivity), matching Filament's Exposure utility (ISO 2720 / saturation-based sensitivity).
type PhysicalCameraExposure struct {
	// Aperture is the lens f-number (N, e.g. 16.0 for f/16). Must be finite and > 0.
	Aperture float32
	// ShutterSpeed is the exposure duration in seconds (t, e.g. 1.0/125.0 for 1/125 s). Must be finite and > 0.
	ShutterSpeed float32
	// Sensitivity is the sensor ISO speed (S, e.g. 100.0 for ISO 100). Must be finite and > 0.
	Sensitivity float32
}

// DefaultPhysicalCameraExposure returns the Sunny-16 outdoor baseline (f/16, 1/125 s, ISO 100; EV100 ≈ 14.97), matching Filament's default Camera exposure.
func DefaultPhysicalCameraExposure() PhysicalCameraExposure {
	return PhysicalCameraExposure{
		Aperture:     16.0,
		ShutterSpeed: 1.0 / 125.0,
		Sensitivity:  100.0,
	}
}

// IndoorPhysicalCameraExposure returns a typical interior exposure baseline (f/2.8, 1/60 s, ISO 400; EV100 ≈ 6.88).
func IndoorPhysicalCameraExposure() PhysicalCameraExposure {
	return PhysicalCameraExposure{
		Aperture:     2.8,
		ShutterSpeed: 1.0 / 60.0,
		Sensitivity:  400.0,
	}
}

// Validate checks that Aperture, ShutterSpeed, and Sensitivity are all finite and strictly positive.
func (c PhysicalCameraExposure) Validate() error {
	if !finite(c.Aperture) || c.Aperture <= 0 {
		return fmt.Errorf("%w: aperture %v must be finite and > 0", ErrInvalidPhotometry, c.Aperture)
	}
	if !finite(c.ShutterSpeed) || c.ShutterSpeed <= 0 {
		return fmt.Errorf("%w: shutter speed %v must be finite and > 0", ErrInvalidPhotometry, c.ShutterSpeed)
	}
	if !finite(c.Sensitivity) || c.Sensitivity <= 0 {
		return fmt.Errorf("%w: sensitivity (ISO) %v must be finite and > 0", ErrInvalidPhotometry, c.Sensitivity)
	}
	return nil
}

// EV100 computes the exposure value at ISO 100 for c: log2((N^2 / t) * (100 / S)).
func (c PhysicalCameraExposure) EV100() float32 {
	return EV100(c.Aperture, c.ShutterSpeed, c.Sensitivity)
}

// Exposure computes the linear photometric exposure multiplier 1 / (1.2 * 2^EV100) for c, ready to multiply linear physical scene radiance (in cd/m^2) or assign to [ToneMapOptions.Exposure].
func (c PhysicalCameraExposure) Exposure() float32 {
	return PhotometricExposureFromCamera(c.Aperture, c.ShutterSpeed, c.Sensitivity)
}

// Luminance returns the average scene luminance in cd/m^2 (nits) that produces a nominal 18% middle-gray exposure under c (spot-meter model with K = 12.5).
func (c PhysicalCameraExposure) Luminance() float32 {
	if c.Validate() != nil {
		return 0
	}
	e := (float64(c.Aperture) * float64(c.Aperture)) / float64(c.ShutterSpeed) * (100.0 / float64(c.Sensitivity))
	return float32(e * (photometryReflectedK / 100.0))
}

// Illuminance returns the incident illuminance in lux that produces a nominal exposure under c (incident-meter model with C = 250).
func (c PhysicalCameraExposure) Illuminance() float32 {
	if c.Validate() != nil {
		return 0
	}
	e := (float64(c.Aperture) * float64(c.Aperture)) / float64(c.ShutterSpeed) * (100.0 / float64(c.Sensitivity))
	return float32(e * (photometryIncidentC / 100.0))
}

// EV100 computes the exposure value at ISO 100 from aperture (f-stop), shutterSpeed (seconds), and sensitivity (ISO):
//
//	EV100 = log2((aperture^2 / shutterSpeed) * (100 / sensitivity))
//
// Returns 0 if any input is non-finite or <= 0.
func EV100(aperture, shutterSpeed, sensitivity float32) float32 {
	if !finite(aperture) || aperture <= 0 || !finite(shutterSpeed) || shutterSpeed <= 0 || !finite(sensitivity) || sensitivity <= 0 {
		return 0
	}
	e := (float64(aperture) * float64(aperture)) / float64(shutterSpeed) * (100.0 / float64(sensitivity))
	return float32(math.Log2(e))
}

// EV100FromLuminance computes EV100 for a reflected scene luminance in cd/m^2 using calibration constant K = 12.5:
//
//	EV100 = log2(luminance * 100 / 12.5)
//
// Returns 0 if luminance is non-finite or <= 0.
func EV100FromLuminance(luminanceCdPerM2 float32) float32 {
	if !finite(luminanceCdPerM2) || luminanceCdPerM2 <= 0 {
		return 0
	}
	return float32(math.Log2(float64(luminanceCdPerM2) * (100.0 / photometryReflectedK)))
}

// EV100FromIlluminance computes EV100 for an incident illuminance in lux using flat-sensor calibration constant C = 250:
//
//	EV100 = log2(illuminance * 100 / 250)
//
// Returns 0 if illuminance is non-finite or <= 0.
func EV100FromIlluminance(illuminanceLux float32) float32 {
	if !finite(illuminanceLux) || illuminanceLux <= 0 {
		return 0
	}
	return float32(math.Log2(float64(illuminanceLux) * (100.0 / photometryIncidentC)))
}

// PhotometricExposure converts EV100 to the linear saturation-based photometric exposure multiplier (ISO 2720, q = 0.65 -> Lmax = 1.2 * 2^EV100):
//
//	exposure = 1 / (1.2 * 2^ev100)
//
// Matches Filament's Exposure::exposure(ev100). Returns 1 if ev100 is NaN or infinite.
func PhotometricExposure(ev100 float32) float32 {
	if !finite(ev100) {
		return 1
	}
	ev := clamp64(float64(ev100), -120, 120)
	return float32(1.0 / (photometrySaturationL0 * math.Exp2(ev)))
}

// PhotometricExposureFromCamera computes [PhotometricExposure]([EV100](aperture, shutterSpeed, sensitivity)) directly without intermediate log2/exp2 rounding. Returns 1 if any parameter is non-finite or <= 0.
func PhotometricExposureFromCamera(aperture, shutterSpeed, sensitivity float32) float32 {
	if !finite(aperture) || aperture <= 0 || !finite(shutterSpeed) || shutterSpeed <= 0 || !finite(sensitivity) || sensitivity <= 0 {
		return 1
	}
	e := (float64(aperture) * float64(aperture)) / float64(shutterSpeed) * (100.0 / float64(sensitivity))
	return float32(1.0 / (photometrySaturationL0 * e))
}

// LuminanceFromEV100 converts EV100 to nominal average scene luminance in cd/m^2 (2^(EV100 - 3) with K = 12.5). Returns 0 if ev100 is non-finite.
func LuminanceFromEV100(ev100 float32) float32 {
	if !finite(ev100) {
		return 0
	}
	return float32(math.Exp2(clamp64(float64(ev100)-3.0, -120, 120)))
}

// IlluminanceFromEV100 converts EV100 to nominal incident illuminance in lux (2.5 * 2^EV100 with C = 250). Returns 0 if ev100 is non-finite.
func IlluminanceFromEV100(ev100 float32) float32 {
	if !finite(ev100) {
		return 0
	}
	return float32(2.5 * math.Exp2(clamp64(float64(ev100), -120, 120)))
}

// WithPhysicalExposure returns a copy of o with Exposure set to cam.Exposure(). If cam is invalid, o is returned unchanged.
func (o ToneMapOptions) WithPhysicalExposure(cam PhysicalCameraExposure) ToneMapOptions {
	if cam.Validate() != nil {
		return o
	}
	o.Exposure = cam.Exposure()
	return o
}

// LumensFromWatts converts electrical power in watts and luminous efficiency in [0, 1] to luminous power in lumens: efficiency * 683 * watts. Non-finite or negative inputs return 0.
func LumensFromWatts(watts, efficiency float32) float32 {
	if !finite(watts) || watts <= 0 || !finite(efficiency) || efficiency <= 0 {
		return 0
	}
	eff := clamp64(float64(efficiency), 0, 1)
	return float32(eff * float64(LuminousEfficacyMax) * float64(watts))
}

// PointLightCandelaFromLumens converts an isotropic point light's luminous power (lumens) to luminous intensity (candela = lumens / (4*pi)), matching glTF KHR_lights_punctual and Filament. Non-finite or negative inputs return 0.
func PointLightCandelaFromLumens(lumens float32) float32 {
	if !finite(lumens) || lumens <= 0 {
		return 0
	}
	return float32(float64(lumens) / (4.0 * math.Pi))
}

// PointLightLumensFromCandela converts an isotropic point light's luminous intensity (candela) to luminous power (lumens = candela * 4*pi). Non-finite or negative inputs return 0.
func PointLightLumensFromCandela(candela float32) float32 {
	if !finite(candela) || candela <= 0 {
		return 0
	}
	return float32(float64(candela) * 4.0 * math.Pi)
}

// SpotLightCandelaFromLumens converts a spot light's luminous power (lumens) to peak luminous intensity (candela).
//
// When focused is true (Filament's focused spotlight reflector), all luminous power is concentrated within the cone of half-angle outerConeRad:
//
//	candela = lumens / (2 * pi * (1 - cos(outerConeRad)))
//
// When focused is false (unfocused / shaded bare bulb, Filament's default SPOT), luminous power is divided by pi (candela = lumens / pi). Non-finite or non-positive inputs return 0.
func SpotLightCandelaFromLumens(lumens, outerConeRad float32, focused bool) float32 {
	if !finite(lumens) || lumens <= 0 {
		return 0
	}
	if !focused {
		return float32(float64(lumens) / math.Pi)
	}
	if !finite(outerConeRad) || outerConeRad <= 0 {
		return 0
	}
	angle := clamp64(float64(outerConeRad), 1e-4, math.Pi)
	solidAngle := 2.0 * math.Pi * (1.0 - math.Cos(angle))
	if solidAngle <= 1e-9 {
		return 0
	}
	return float32(float64(lumens) / solidAngle)
}

// SpotLightLumensFromCandela is the inverse of [SpotLightCandelaFromLumens]. Non-finite or non-positive inputs return 0.
func SpotLightLumensFromCandela(candela, outerConeRad float32, focused bool) float32 {
	if !finite(candela) || candela <= 0 {
		return 0
	}
	if !focused {
		return float32(float64(candela) * math.Pi)
	}
	if !finite(outerConeRad) || outerConeRad <= 0 {
		return 0
	}
	angle := clamp64(float64(outerConeRad), 1e-4, math.Pi)
	solidAngle := 2.0 * math.Pi * (1.0 - math.Cos(angle))
	return float32(float64(candela) * solidAngle)
}

// AreaLightLuminanceFromLumens converts a Lambertian one-sided area light's luminous power (lumens) and surface area (m^2) to luminance in cd/m^2 (nits = lumens / (pi * areaM2)). Non-finite or non-positive inputs return 0.
func AreaLightLuminanceFromLumens(lumens, areaM2 float32) float32 {
	if !finite(lumens) || lumens <= 0 || !finite(areaM2) || areaM2 <= 0 {
		return 0
	}
	return float32(float64(lumens) / (math.Pi * float64(areaM2)))
}

// AreaLightLumensFromLuminance is the inverse of [AreaLightLuminanceFromLumens]: lumens = nits * pi * areaM2. Non-finite or non-positive inputs return 0.
func AreaLightLumensFromLuminance(nits, areaM2 float32) float32 {
	if !finite(nits) || nits <= 0 || !finite(areaM2) || areaM2 <= 0 {
		return 0
	}
	return float32(float64(nits) * math.Pi * float64(areaM2))
}

// PreExposeLightRig returns a deep copy of rig with every light intensity (directional, point, spot, ambient, and hemisphere) multiplied by [PhotometricExposure](ev100).
//
// Pre-exposing physically-scaled lights (e.g. a 100,000 lux sun) on the CPU before uploading to the GPU keeps HDR lighting values inside IEEE 754 float16 range (<= 65504) without clipping, matching Filament's pre-exposed lighting pipeline; pair with ToneMapOptions.Exposure = 1.0 so exposure is not applied twice.
func PreExposeLightRig(rig LightRig, ev100 float32) LightRig {
	exp := PhotometricExposure(ev100)
	out := rig
	out.Ambient.Intensity *= exp
	out.Hemisphere.Intensity *= exp
	if len(rig.Directional) > 0 {
		out.Directional = make([]DirectionalLight, len(rig.Directional))
		copy(out.Directional, rig.Directional)
		for i := range out.Directional {
			out.Directional[i].Intensity *= exp
		}
	}
	if len(rig.Point) > 0 {
		out.Point = make([]PointLight, len(rig.Point))
		copy(out.Point, rig.Point)
		for i := range out.Point {
			out.Point[i].Intensity *= exp
		}
	}
	if len(rig.Spot) > 0 {
		out.Spot = make([]SpotLight, len(rig.Spot))
		copy(out.Spot, rig.Spot)
		for i := range out.Spot {
			out.Spot[i].Intensity *= exp
		}
	}
	return out
}
