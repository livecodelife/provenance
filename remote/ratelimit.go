package remote

// sedum:anchor:imports
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-669b20af","gen":"sha256:52c613d8624631cabfd3c33cd2c151505f3dcc7c7ea6ba688e9f264a51476ac1","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"remote/ratelimit.go","path":"errors"},"kwargs":"sha256:60e3aba4194851423cdf536a4b5af8442050deb33747ef9edd171b5db9efd7b5","body":"sha256:2b718237ba0a56467c8fd494cc131e942ef410e6228c03b644d70476c71862dc"}
import "errors"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-dd711528","gen":"sha256:6c8f77270fd76afc1534af1e57f4a20ec55c7b0baf3abe4605e98bb7966dbf6a","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"remote/ratelimit.go","path":"fmt"},"kwargs":"sha256:5ec7fa1bad28822aa1fb05356b8eb3d3dede955a363cc44ba3aa70f9fc12ac2d","body":"sha256:bcbac51883cbf8064e9196b371cb880cee429866652447ad557533d817857609"}
import "fmt"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-e77bb3d3","gen":"sha256:c4d214cd59013b070738fd50c2714b62f4b055f7b23e00721f172eecbed5e598","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"remote/ratelimit.go","path":"context"},"kwargs":"sha256:0b090e3e7a06ec33bed3df9b54a551baf98995f2f08c4baeda51aa13a856660b","body":"sha256:0f7443fb25d7ad6a970617d4d0df6123283e24801b94c1d84fbe431230f31e1e"}
import "context"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-e77bb3d3","gen":"sha256:c4d214cd59013b070738fd50c2714b62f4b055f7b23e00721f172eecbed5e598","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"remote/ratelimit.go","path":"time"},"kwargs":"sha256:f8d528f0c83bab421787575abb38569befe777f1c7c1fba7b4d38669acefcbc6","body":"sha256:e99128ebf4e36998f40b33adf2eef57f4d6c315f1a4d1bdd3b7fc09a0d7bc82d"}
import "time"

// /sedum:addImport

// sedum:anchor:decls
// sedum:setMethod {"v":2,"tier":"owned","record":"prov-2026-2493fd52","gen":"sha256:bc29532f00d18bb6657f68bf3ef76732a50830f6c918a983a2308adde8ae00ee","pkg":"sha256:8ea07fc52bbc260836983438ef08ad02746b86a1028c8b1a51b60eeb7b83cc2b","id":{"file":"remote/ratelimit.go","name":"Unwrap","receiver":"RateLimitedError"},"kwargs":"sha256:4582d78ec7368c6bd85029c11613316134a085b9bf5558cfbf1503a0075a301d","body":"sha256:a721a6048f812ab26247a1f3bdd2c89f02b56054066b498341db4a5cedbbf2f7"}
func (e *RateLimitedError) Unwrap() error {
	return e.Err
}

// /sedum:setMethod
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-2ef9c8c0","gen":"sha256:9a11d014372b115d852203902d5b4f79b24743b0f6daf3be74e6b624a96b2e7a","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"remote/ratelimit.go","name":"sleepFor"},"kwargs":"sha256:c7f02f5525549c145a0574b7f3054f7731ec58a11686bab2096624d2107df3fe","body":"sha256:59b626018698e643bc1a7747d3bfbd2e03171d49d143c8666b52f80d5b614c53"}
func sleepFor(ctx context.Context, p Pacing, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	if p.Sleep != nil {
		return p.Sleep(ctx, d)
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// /sedum:setFunction
// sedum:setMethod {"v":2,"tier":"owned","record":"prov-2026-3578f662","gen":"sha256:bcca76238c24166aabb0f114728ec1736e6831bc167dd6aceb54a1a07b2dd120","pkg":"sha256:8ea07fc52bbc260836983438ef08ad02746b86a1028c8b1a51b60eeb7b83cc2b","id":{"file":"remote/ratelimit.go","name":"paced","receiver":"Client"},"kwargs":"sha256:5962fdb2dff57f91973e37fcabb37f8ef82894323596869e7b2cbae0e42cab8a","body":"sha256:db6cfbb30158d44ce32b7ab4ba574be8f2fb45bc2719fc74f68dd8fe6e44a4b1"}
func (c *Client) paced(ctx context.Context, fn func() error) error {
	if err := c.pace(ctx); err != nil {
		return err
	}
	attempt := 0
	for {
		err := fn()
		now := time.Now()
		if c.Pacing.Now != nil {
			now = c.Pacing.Now()
		}
		c.last = now
		if err == nil {
			return nil
		}
		d, ok := RateLimitWait(err)
		if !ok || c.Pacing.MaxWait <= 0 {
			return err
		}
		attempt++
		wait := d
		if wait <= 0 {
			wait = backoffWait(c.Pacing.Backoff, attempt)
		}
		if c.waited+wait > c.Pacing.MaxWait {
			return &RateLimitedError{Waited: c.waited, Err: err}
		}
		if c.Pacing.Notify != nil {
			c.Pacing.Notify(wait, attempt, err)
		}
		if serr := sleepFor(ctx, c.Pacing, wait); serr != nil {
			return serr
		}
		c.waited += wait
	}
}

// /sedum:setMethod
// sedum:setMethod {"v":2,"tier":"owned","record":"prov-2026-387d13cd","gen":"sha256:3d1f4a3d752581bbdd9584292e6cf9173d1fc6426ade9d881b1f52f65d38fd88","pkg":"sha256:8ea07fc52bbc260836983438ef08ad02746b86a1028c8b1a51b60eeb7b83cc2b","id":{"file":"remote/ratelimit.go","name":"pace","receiver":"Client"},"kwargs":"sha256:32e18a773ab304c731dd11ccdd39977978cb29fbc5822b869e4a92bb3dddc3c3","body":"sha256:d6fec83f9b4cd6cfbcb8fb544ad535701314adf1c1d25fbbc5d0f97735c33390"}
func (c *Client) pace(ctx context.Context) error {
	if c.Pacing.Interval <= 0 {
		return nil
	}
	if c.last.IsZero() {
		return nil
	}
	now := time.Now()
	if c.Pacing.Now != nil {
		now = c.Pacing.Now()
	}
	remaining := c.Pacing.Interval - now.Sub(c.last)
	if remaining > 0 {
		return sleepFor(ctx, c.Pacing, remaining)
	}
	return nil
}

// /sedum:setMethod
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-669b20af","gen":"sha256:52c613d8624631cabfd3c33cd2c151505f3dcc7c7ea6ba688e9f264a51476ac1","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"remote/ratelimit.go","name":"RateLimitWait"},"kwargs":"sha256:68cfefaac53e14fc538937eae9e069520f901536a3980804f689c88abb70cb47","body":"sha256:8044d71cd4c44e421d33af46992febdeb70617fcb40121a4ec41f46b5bdc5c92"}
func RateLimitWait(err error) (time.Duration, bool) {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return 0, false
	}
	if apiErr.Status == 429 || (apiErr.Status == 502 && apiErr.Code == "upstream_error") {
		return apiErr.RetryAfter, true
	}
	return 0, false
}

// /sedum:setFunction
// sedum:setType {"v":2,"tier":"owned","record":"prov-2026-acd43104","gen":"sha256:91412cca1042aec3630d7786fbc3e6c3bcd300fffa599d7f7be08e188e1501b6","pkg":"sha256:ebb283283a745fdc09f0294b6e79bd879a830829cb964550ec6b4432fee5bb72","id":{"file":"remote/ratelimit.go","name":"RateLimitedError"},"kwargs":"sha256:8ada570fa51abf41ce9835804654c47218ed67494601c2061503813bffe03c58","body":"sha256:a243eb7c07ef47196dd70a1f686bb8f702e009269c8ea5559003ef62c7cb06a6"}
type RateLimitedError struct {
	Waited time.Duration
	Err    error
}

// /sedum:setType
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-d814983c","gen":"sha256:d0e9b5500efc1fe48658cc6bfc8dbc512bd7be0613fe3e8de6b243732aa3b62f","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"remote/ratelimit.go","name":"backoffWait"},"kwargs":"sha256:7b7801a1b6344ddbd2c716a85da879a55f83ee308998010c0de42d61794b7cc0","body":"sha256:d6ad81dcd1adc5bc6cbf9127b0f05d87c019df74e19dfbbec64503f02b848a61"}
func backoffWait(base time.Duration, attempt int) time.Duration {
	const maxWait = 60 * time.Second
	if base <= 0 {
		base = 5 * time.Second
	}
	if attempt < 1 {
		attempt = 1
	}
	d := base
	for i := 1; i < attempt; i++ {
		if d >= maxWait/2 {
			return maxWait
		}
		d *= 2
	}
	if d > maxWait {
		return maxWait
	}
	return d
}

// /sedum:setFunction
// sedum:setMethod {"v":2,"tier":"owned","record":"prov-2026-dd711528","gen":"sha256:6c8f77270fd76afc1534af1e57f4a20ec55c7b0baf3abe4605e98bb7966dbf6a","pkg":"sha256:8ea07fc52bbc260836983438ef08ad02746b86a1028c8b1a51b60eeb7b83cc2b","id":{"file":"remote/ratelimit.go","name":"Error","receiver":"RateLimitedError"},"kwargs":"sha256:57a75cb457e8785e151f1a856d693df3ae8902f28b05890d3c9d3e3d172a2891","body":"sha256:6875705321416179fb3594741b1d227923a1b5af7c17c19ac0f11d57a67a198f"}
func (e *RateLimitedError) Error() string {
	return fmt.Sprintf("PDS rate limit still in effect after waiting %s: %s", e.Waited, e.Err)
}

// /sedum:setMethod
// sedum:setType {"v":2,"tier":"owned","record":"prov-2026-e77bb3d3","gen":"sha256:c4d214cd59013b070738fd50c2714b62f4b055f7b23e00721f172eecbed5e598","pkg":"sha256:ebb283283a745fdc09f0294b6e79bd879a830829cb964550ec6b4432fee5bb72","id":{"file":"remote/ratelimit.go","name":"Pacing"},"kwargs":"sha256:bcab964a6d1cc66512d79a9461905648d052e5410a263a6b18378869bdb3327a","body":"sha256:62498a06bdcf54dd803448ffafa8c37ea4ed9099719251af70c4e161180ee5bb"}
type Pacing struct {
	Interval time.Duration
	MaxWait  time.Duration
	Backoff  time.Duration
	Sleep    func(ctx context.Context, d time.Duration) error
	Now      func() time.Time
	Notify   func(wait time.Duration, attempt int, err error)
}

// /sedum:setType
