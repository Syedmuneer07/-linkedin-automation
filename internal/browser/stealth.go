package browser

import (
	"github.com/Syedmuneer07/linkedin-automation/internal/config"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/go-rod/stealth"
)

// InitStealth initializes a browser with anti-detection measures
func InitStealth(cfg *config.Config) (*rod.Browser, *rod.Page, error) {
	// Configure launcher with stealth options
	l := launcher.New().
		Headless(cfg.Headless).
		Set("disable-blink-features", "AutomationControlled").
		Set("excludeSwitches", "enable-automation").
		Set("disable-infobars", "true").
		Set("useAutomationExtension", "false").
		Set("disable-web-security", "true").
		Set("disable-features", "IsolateOrigins,site-per-process").
		UserDataDir(cfg.UserDataDir)

	// Additional flags for better stealth
	l = l.Set("disable-blink-features", "AutomationControlled")
	l = l.Set("disable-dev-shm-usage", "true")
	l = l.Set("no-sandbox", "true")

	url := l.MustLaunch()

	// Create browser instance
	browser := rod.New().
		ControlURL(url).
		MustConnect()

	// Create stealth page
	page := stealth.MustPage(browser)

	// Configure realistic viewport
	page.MustSetViewport(1920, 1080, 1, false)

	// Set realistic user agent
	userAgent := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
	page.MustSetUserAgent(&proto.NetworkSetUserAgentOverride{
		UserAgent: userAgent,
		Platform:  "Win32",
	})

	// Set additional headers
	page.MustSetExtraHeaders(
		"Accept-Language", "en-US,en;q=0.9",
		"Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8",
	)

	// Override navigator properties to appear more human
	page.MustEval(`() => {
		// Override the navigator.webdriver property
		Object.defineProperty(navigator, 'webdriver', {
			get: () => undefined
		});

		// Override the navigator.plugins property
		Object.defineProperty(navigator, 'plugins', {
			get: () => [1, 2, 3, 4, 5]
		});

		// Override the navigator.languages property
		Object.defineProperty(navigator, 'languages', {
			get: () => ['en-US', 'en']
		});

		// Add chrome property
		window.chrome = {
			runtime: {}
		};

		// Override permissions
		const originalQuery = window.navigator.permissions.query;
		window.navigator.permissions.query = (parameters) => (
			parameters.name === 'notifications' ?
				Promise.resolve({ state: Notification.permission }) :
				originalQuery(parameters)
		);
	}`)

	return browser, page, nil
}

// InjectFingerprint injects realistic browser fingerprint
func InjectFingerprint(page *rod.Page) error {
	_, err := page.Eval(`() => {
		// Randomize canvas fingerprint
		const originalToDataURL = HTMLCanvasElement.prototype.toDataURL;
		HTMLCanvasElement.prototype.toDataURL = function(type) {
			const dataURL = originalToDataURL.apply(this, arguments);
			const noise = Math.random() * 0.0001;
			return dataURL + noise;
		};

		// Randomize WebGL fingerprint
		const getParameter = WebGLRenderingContext.prototype.getParameter;
		WebGLRenderingContext.prototype.getParameter = function(parameter) {
			if (parameter === 37445) {
				return 'Intel Inc.';
			}
			if (parameter === 37446) {
				return 'Intel Iris OpenGL Engine';
			}
			return getParameter.apply(this, arguments);
		};

		// Screen resolution variation
		Object.defineProperty(window.screen, 'width', {
			get: () => 1920
		});
		Object.defineProperty(window.screen, 'height', {
			get: () => 1080
		});

		// Hardware concurrency
		Object.defineProperty(navigator, 'hardwareConcurrency', {
			get: () => 8
		});

		// Device memory
		Object.defineProperty(navigator, 'deviceMemory', {
			get: () => 8
		});
	}`)

	return err
}

// SetRealisticTimezone sets timezone to match IP location
func SetRealisticTimezone(page *rod.Page, timezone string) error {
	return proto.EmulationSetTimezoneOverride{TimezoneID: timezone}.Call(page)
}

// EnableStealthMode applies all stealth techniques
func EnableStealthMode(page *rod.Page) error {
	// Inject fingerprint spoofing
	if err := InjectFingerprint(page); err != nil {
		return err
	}

	// Set realistic timezone (EST for US)
	if err := SetRealisticTimezone(page, "America/New_York"); err != nil {
		return err
	}

	return nil
}
