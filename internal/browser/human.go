package browser

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// HumanBehavior simulates realistic human interaction patterns
type HumanBehavior struct {
	page *rod.Page
}

// NewHumanBehavior creates a new human behavior simulator
func NewHumanBehavior(page *rod.Page) *HumanBehavior {
	return &HumanBehavior{page: page}
}

// HumanType simulates human typing with realistic delays
func (h *HumanBehavior) HumanType(element *rod.Element, text string) {
	element.MustClick()
	h.RandomDelay(100, 300)

	for _, char := range text {
		element.MustInput(string(char))
		// Variable typing speed: 50-200ms per keystroke
		delay := rand.Intn(150) + 50
		time.Sleep(time.Duration(delay) * time.Millisecond)
	}
}

// HumanClick simulates human click with slight randomization
func (h *HumanBehavior) HumanClick(element *rod.Element) {
	box := element.MustShape().Box()

	// Click at random position within element (avoid exact center)
	offsetX := (rand.Float64() - 0.5) * 0.8 // 80% of width, centered
	offsetY := (rand.Float64() - 0.5) * 0.8 // 80% of height, centered
	
	x := box.X + box.Width/2 + (offsetX * box.Width)
	y := box.Y + box.Height/2 + (offsetY * box.Height)

	// Move mouse to position with slight curve
	h.moveMouseWithCurve(x, y)
	
	h.RandomDelay(50, 150)
	h.page.Mouse.MustClick(proto.InputMouseButtonLeft)
}

// moveMouseWithCurve moves mouse in a curved path (more human-like)
func (h *HumanBehavior) moveMouseWithCurve(targetX, targetY float64) {
	// Get current position
	currentPos := h.page.Mouse.Position()
	
	// Calculate distance
	dx := targetX - currentPos.X
	dy := targetY - currentPos.Y
	
	// Number of steps based on distance
	steps := int(10 + rand.Intn(5))
	
	for i := 1; i <= steps; i++ {
		progress := float64(i) / float64(steps)
		
		// Add bezier curve effect
		curve := progress * (2 - progress) // Ease out quad
		
		x := currentPos.X + dx*curve
		y := currentPos.Y + dy*curve
		
		// Add small random jitter
		x += (rand.Float64() - 0.5) * 2
		y += (rand.Float64() - 0.5) * 2
		
		h.page.Mouse.MustMoveTo(x, y)
		time.Sleep(time.Duration(5+rand.Intn(10)) * time.Millisecond)
	}
}

// RandomMouseMovement simulates natural mouse movement
func (h *HumanBehavior) RandomMouseMovement() {
	movements := rand.Intn(3) + 2 // 2-4 movements
	
	for i := 0; i < movements; i++ {
		x := rand.Float64() * 1000
		y := rand.Float64() * 800
		
		h.moveMouseWithCurve(x, y)
		h.RandomDelay(100, 300)
	}
}

// RandomScroll performs realistic scrolling behavior
func (h *HumanBehavior) RandomScroll() {
	scrolls := rand.Intn(3) + 2 // 2-4 scrolls
	
	for i := 0; i < scrolls; i++ {
		// Variable scroll distance
		delta := rand.Float64()*300 + 100
		
		// Sometimes scroll up
		if rand.Float64() < 0.2 {
			delta = -delta
		}
		
		h.page.Mouse.MustScroll(0, delta)
		h.RandomDelay(500, 1500)
	}
}

// RandomDelay introduces random delay (in milliseconds)
func (h *HumanBehavior) RandomDelay(minMs, maxMs int) {
	if maxMs <= minMs {
		maxMs = minMs + 1
	}
	delay := rand.Intn(maxMs-minMs) + minMs
	time.Sleep(time.Duration(delay) * time.Millisecond)
}

// ReadingPause simulates time spent reading content
func (h *HumanBehavior) ReadingPause(wordsCount int) {
	// Average reading speed: 200-250 words per minute
	// That's ~4 words per second, or ~250ms per word
	baseTime := wordsCount * 250
	
	// Add randomization (±30%)
	variance := int(float64(baseTime) * 0.3)
	actualTime := baseTime + rand.Intn(variance*2) - variance
	
	if actualTime < 500 {
		actualTime = 500 // Minimum half second
	}
	
	time.Sleep(time.Duration(actualTime) * time.Millisecond)
}

// ThinkingPause simulates thinking/decision time
func (h *HumanBehavior) ThinkingPause() {
	// Humans typically pause 1-3 seconds when making decisions
	h.RandomDelay(1000, 3000)
}

// MoveAndClick combines realistic mouse movement and click
func (h *HumanBehavior) MoveAndClick(element *rod.Element) {
	// Small pause before moving (attention shift)
	h.RandomDelay(200, 500)
	
	// Move to element
	h.HumanClick(element)
}

// ScrollToElement scrolls element into view naturally
func (h *HumanBehavior) ScrollToElement(element *rod.Element) {
	box := element.MustShape().Box()
	
	// Scroll to position with random offset
	offset := rand.Float64()*100 - 50
	targetY := box.Y + offset
	
	// Smooth scroll in steps
	steps := rand.Intn(5) + 3
	for i := 0; i < steps; i++ {
		delta := targetY / float64(steps)
		h.page.Mouse.MustScroll(0, delta)
		h.RandomDelay(100, 200)
	}
}