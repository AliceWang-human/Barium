package engine

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hacrubin/hacbox/core-daemon/internal/model"
	"github.com/hacrubin/hacbox/core-daemon/internal/userfile"
	"github.com/hacrubin/hacbox/core-shared/controller"
	"github.com/hacrubin/hacbox/core-shared/outboundgroup"
	coreruntime "github.com/hacrubin/hacbox/core-shared/runtime"
	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/common/urltest"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	E "github.com/sagernet/sing/common/exceptions"
	singjson "github.com/sagernet/sing/common/json"
	N "github.com/sagernet/sing/common/network"
	"github.com/sagernet/sing/service"
	"github.com/sagernet/sing/service/filemanager"
	"github.com/sagernet/sing/service/pause"
)

type Engine struct {
	mu         sync.Mutex
	modes      *macModes
	workingDir string
	tempDir    string
	box        *box.Box
	ctx        context.Context
	cancel     context.CancelFunc
	tunLive    atomic.Bool
	pauseMgr   pause.Manager
	trimTimer  *time.Timer
	tracker    *TrafficTracker
	logHub     *LogHub
	primaryTag string
	tsGen      uint64
	tsActive   bool
	tsStatus   *model.TailscaleStatusSnapshot
	tsListener func(model.TailscaleStatusSnapshot)
}

func New(workingDir, tempDir string) *Engine {
	_ = os.MkdirAll(workingDir, 0o755)
	_ = os.MkdirAll(tempDir, 0o755)
	return &Engine{
		workingDir: workingDir,
		tempDir:    tempDir,
		logHub:     NewLogHub(),
	}
}

func Version() string {
	return fmt.Sprintf("sing-box %s (%s %s/%s)", C.Version, runtime.Version(), runtime.GOOS, runtime.GOARCH)
}

func SingBoxVersion() string {
	return C.Version
}

func (e *Engine) LogHub() *LogHub {
	return e.logHub
}

func nullLogOutput() string {
	if runtime.GOOS == "windows" {
		return `\\.\NUL`
	}
	return "/dev/null"
}

func (e *Engine) newBaseContext() context.Context {
	return e.newRoutingContext(nil)
}

func (e *Engine) newRoutingContext(modes *macModes) context.Context {
	ctx := service.ContextWithDefaultRegistry(context.Background())
	wd := e.workingDir
	td := e.tempDir
	if wd == "" {
		wd = "."
	}
	if td == "" {
		td = os.TempDir()
	}
	ctx = filemanager.WithDefault(ctx, wd, td, os.Getuid(), os.Getgid())
	ctx = pause.WithDefaultManager(ctx)
	ctx = service.ContextWithPtr(ctx, urltest.NewHistoryStorage())
	var inbounds adapter.InboundRegistry = include.InboundRegistry()
	if modes != nil {
		ctx = service.ContextWithRegistry(ctx, &modeRegistry{service.RegistryFromContext(ctx), modes})
		inbounds = &modeInbounds{inbounds, modes}
	}
	return box.Context(
		ctx,
		inbounds,
		outboundgroup.NewOutboundRegistry(),
		outboundgroup.NewEndpointRegistry(),
		coreruntime.WrapDNSTransportRegistry(include.DNSTransportRegistry()),
		coreruntime.WrapServiceRegistry(include.ServiceRegistry()),
		include.CertificateProviderRegistry(),
	)
}

// decodeListeners is also used to inspect the mixed listener of an already
// running session. Only parseNetworkOptions may prepare a new runtime.
func decodeListeners(ctx context.Context, configJson string) (option.Options, error) {
	opts, err := singjson.UnmarshalExtendedContext[option.Options](ctx, []byte(configJson))
	if err != nil {
		return option.Options{}, E.Cause(err, "invalid sing-box config")
	}
	if policy := model.DesktopNetwork(); policy != nil {
		if err := validateMacListeners(opts, *policy); err != nil {
			return option.Options{}, err
		}
	}
	return opts, nil
}

func parseSingBoxOptions(ctx context.Context, configJson string) (option.Options, error) {
	// Probes and standalone config checks have no local TUN consent.
	return parseNetworkOptions(ctx, configJson, false)
}

func parseNetworkOptions(ctx context.Context, configJson string, tunEnabled bool) (option.Options, error) {
	opts, err := decodeListeners(ctx, configJson)
	if err != nil {
		return option.Options{}, err
	}
	if policy := model.DesktopNetwork(); policy != nil {
		// Raw profiles can supply log.output, bypassing the private store.
		if opts.Log != nil {
			opts.Log.Output = nullLogOutput()
		}
		if err := validateMacTun(opts, *policy, tunEnabled); err != nil {
			return option.Options{}, err
		}
	}
	return opts, nil
}

func (e *Engine) CheckConfig(configJson string) error {
	return e.CheckConfigWithController(configJson, controller.Settings{})
}

// CheckConfigWithController validates configJson with the managed external controllers
// applied, including effective TCP listener conflict checks, without binding any sockets
// or leaking device-local secrets into preview outputs.
func (e *Engine) CheckConfigWithController(configJson string, external controller.Settings) error {
	return e.CheckConfigWithNetworkMode(configJson, external, false)
}

// CheckConfigWithNetworkMode verifies the local setting against the final
// configuration after subscription, raw profile and override processing.
func (e *Engine) CheckConfigWithNetworkMode(configJson string, external controller.Settings, tunEnabled bool) error {
	if err := model.CheckLabController(external); err != nil {
		return err
	}
	if err := external.Validate(0); err != nil {
		return err
	}
	if err := controller.CheckEffectiveConflicts(configJson, external); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(e.newBaseContext())
	defer cancel()

	opts, err := parseNetworkOptions(ctx, configJson, tunEnabled)
	if err != nil {
		return err
	}
	effective := external
	// Do not require offline dashboard static files to be unpacked just to validate config syntax.
	effective.Native.Dashboard = false
	if err := effective.Apply(&opts); err != nil {
		return err
	}
	instance, err := box.New(box.Options{
		Context: ctx,
		Options: opts,
	})
	if err != nil {
		return err
	}
	_ = instance.Close()
	return nil
}

func (e *Engine) Start(configJson string) error {
	return e.StartWithController(configJson, controller.Settings{})
}

// StartWithController keeps device-local credentials out of previews and probes.
func (e *Engine) StartWithController(configJson string, external controller.Settings) error {
	return e.StartWithProfiles(configJson, external, controller.RuntimeProfiles{})
}

func (e *Engine) StartWithProfiles(configJson string, external controller.Settings, profiles controller.RuntimeProfiles) error {
	return e.StartWithNetworkMode(configJson, external, profiles, false)
}

// StartWithNetworkMode takes the device-local TUN choice separately from the
// untrusted sing-box configuration. Recheck authorization at actual startup.
func (e *Engine) StartWithNetworkMode(configJson string, external controller.Settings, profiles controller.RuntimeProfiles, tunEnabled bool) error {
	return e.startWithModes(configJson, external, profiles, tunEnabled, nil)
}

func (e *Engine) startWithModes(configJson string, external controller.Settings, profiles controller.RuntimeProfiles, tunEnabled bool, modes *macModes) error {
	if err := model.CheckLabController(external); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()

	ctx, cancel := context.WithCancel(e.newRoutingContext(modes))
	opts, err := parseNetworkOptions(ctx, configJson, tunEnabled)
	if err != nil {
		cancel()
		return err
	}
	if tunEnabled {
		if err := checkTunAuthorization(); err != nil {
			cancel()
			return err
		}
	}
	if e.box != nil {
		_ = e.stopLocked()
	}
	if opts.Log == nil {
		opts.Log = &option.LogOptions{}
	}
	opts.Log.DisableColor = true
	if opts.Log.Output == "" {
		opts.Log.Output = nullLogOutput()
	}
	maxLogLevel := log.LevelInfo
	if opts.Log.Level != "" {
		if parsed, parseErr := log.ParseLevel(opts.Log.Level); parseErr == nil {
			maxLogLevel = parsed
		}
	}
	e.logHub.SetMaxLevel(maxLogLevel)

	if err := external.Apply(&opts); err != nil {
		cancel()
		return err
	}
	coreruntime.EnsureImplicitCacheFile(&opts)
	if external.Enabled {
		ctx = controller.WithProfileNames(ctx, opts, profiles.Names)
	}

	if tunEnabled {
		ctx = withManagedTun(ctx, &e.tunLive)
	}
	instance, err := box.New(box.Options{
		Context: ctx,
		Options: opts,
	})
	if err != nil {
		cancel()
		return E.Cause(err, "create sing-box instance")
	}
	lf := service.FromContext[log.Factory](ctx)
	if lf != nil {
		lf.AttachPlatformWriter(e.logHub)
	}
	if err := coreruntime.AttachClashModeIfNeeded(ctx, opts, lf); err != nil {
		_ = instance.Close()
		cancel()
		return E.Cause(err, "attach clash mode manager")
	}

	tracker := NewTrafficTracker()
	tracker.activeProfileID = profiles.ActiveID
	instance.Router().AppendTracker(tracker)

	err = instance.Start()
	if filepath.Base(e.workingDir) == "runtime" {
		_ = userfile.RestoreRuntimeOwnership(filepath.Dir(e.workingDir))
	}
	if err != nil {
		tracker.shutdown()
		_ = instance.Close()
		cancel()
		return E.Cause(err, "start sing-box instance")
	}

	// A successful start includes the privileged route and DNS acknowledgement.
	if model.IsMacRelease() && tunEnabled && !e.tunLive.Load() {
		tracker.shutdown()
		_ = instance.Close()
		cancel()
		return fmt.Errorf("mac_tun_start_failed")
	}
	e.box = instance
	e.modes = modes
	e.ctx = coreruntime.WithGroupProbeURLs(ctx, opts)
	e.cancel = cancel
	e.pauseMgr = service.FromContext[pause.Manager](ctx)
	e.tracker = tracker
	e.startTailscaleWatcherLocked(ctx)
	e.trimTimer = time.AfterFunc(10*time.Second, func() {
		if ctx.Err() == nil {
			debug.FreeOSMemory()
		}
	})
	return nil
}

func (e *Engine) Stop() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.stopLocked()
}

func (e *Engine) stopLocked() error {
	var firstErr error
	e.tunLive.Store(false)
	if e.tracker != nil {
		e.tracker.shutdown()
	}
	if e.box != nil {
		if err := e.box.Close(); err != nil {
			firstErr = err
		}
		e.box = nil
	}
	if e.cancel != nil {
		e.cancel()
		e.cancel = nil
	}
	if e.trimTimer != nil {
		e.trimTimer.Stop()
		e.trimTimer = nil
	}
	e.ctx = nil
	e.modes = nil
	e.pauseMgr = nil
	e.tracker = nil
	e.primaryTag = ""
	e.tsGen++
	hadTailscale := e.tsActive
	e.tsActive = false
	e.tsStatus = nil
	tsCb := e.tsListener
	if hadTailscale && tsCb != nil {
		go tsCb(model.TailscaleStatusSnapshot{
			Running:        false,
			EndpointActive: false,
			Peers:          []model.TailscalePeerStatus{},
		})
	}
	runtime.GC()
	debug.FreeOSMemory()
	return firstErr
}

func (e *Engine) ManagedTunActive() bool { return e.tunLive.Load() }

func (e *Engine) IsRunning() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.box != nil
}

func (e *Engine) SetPrimaryTag(tag string) {
	e.mu.Lock()
	e.primaryTag = tag
	e.mu.Unlock()
}

func (e *Engine) PrimaryTag() string {
	e.mu.Lock()
	tag := e.primaryTag
	e.mu.Unlock()
	return tag
}

func (e *Engine) ApplySelections(selections map[string]string) {
	e.mu.Lock()
	inst := e.box
	e.mu.Unlock()
	coreruntime.ApplySelections(inst, selections)
}

func (e *Engine) SelectOutbound(groupTag, targetTag string) error {
	e.mu.Lock()
	inst := e.box
	e.mu.Unlock()
	return coreruntime.SelectOutbound(inst, groupTag, targetTag)
}

func (e *Engine) OutboundGroups() []model.OutboundGroupSnapshot {
	e.mu.Lock()
	inst := e.box
	ctx := e.ctx
	e.mu.Unlock()
	raw := coreruntime.SnapshotGroups(inst, ctx)
	out := make([]model.OutboundGroupSnapshot, len(raw))
	for i, s := range raw {
		out[i] = model.OutboundGroupSnapshot{
			Tag:        s.Tag,
			Type:       s.Type,
			Selected:   s.Selected,
			Resolved:   s.Resolved,
			Chain:      s.Chain,
			DelayMs:    s.DelayMs,
			Selectable: s.Selectable,
			All:        s.All,
			Delays:     s.Delays,
		}
	}
	return out
}

func (e *Engine) TestOutboundGroup(parentCtx context.Context, groupTag, testURL string, timeoutMs int) (map[string]int, error) {
	return e.TestOutboundGroupStream(parentCtx, groupTag, testURL, timeoutMs, 24, nil)
}

func (e *Engine) TestOutboundGroupStream(
	parentCtx context.Context,
	groupTag, testURL string,
	timeoutMs, concurrency int,
	onResult func(tag string, delayMs int),
) (map[string]int, error) {
	e.mu.Lock()
	inst := e.box
	boxCtx := e.ctx
	e.mu.Unlock()
	return coreruntime.TestGroupWithOptions(parentCtx, boxCtx, inst, groupTag, testURL, timeoutMs, concurrency, onResult)
}

func (e *Engine) TestSingleOutbound(parentCtx context.Context, outboundTag, testURL string, timeoutMs int) (int, bool, error) {
	e.mu.Lock()
	if e.macDirectLocked() && strings.TrimSpace(outboundTag) != "direct" {
		e.mu.Unlock()
		return 0, false, nil
	}
	inst := e.box
	boxCtx := e.ctx
	e.mu.Unlock()
	return coreruntime.TestSingleOutbound(parentCtx, boxCtx, inst, outboundTag, testURL, timeoutMs)
}

func (e *Engine) SetOutboundDelay(outboundTag string, delayMs int) {
	e.mu.Lock()
	inst := e.box
	boxCtx := e.ctx
	e.mu.Unlock()
	coreruntime.SetOutboundDelay(boxCtx, inst, outboundTag, delayMs)
}

// ProxyDialer returns the active primary proxy outbound (or WireGuard endpoint) dialer so internal
// diagnostics (such as Egress IP inspection) and WinBridge UDP always traverse the true proxy exit.
func (e *Engine) ProxyDialer() N.Dialer {
	return e.DialerForTag("")
}

// DialerForTag returns the dialer for the requested outbound/policy group tag, falling back to primaryTag.
func (e *Engine) DialerForTag(preferredTag string) N.Dialer {
	e.mu.Lock()
	// A retained proxy outbound is for existing streams only in Direct mode.
	if e.macDirectLocked() {
		e.mu.Unlock()
		return nil
	}
	inst := e.box
	tag := strings.TrimSpace(preferredTag)
	if tag == "" {
		tag = e.primaryTag
	}
	e.mu.Unlock()
	if inst == nil {
		return nil
	}
	if d := coreruntime.ResolveProxyDialer(inst, tag); d != nil {
		return d
	}
	return lookupDialer(inst, "proxy")
}

// IsOutboundDirect reports whether the requested outbound/policy group resolves to direct.
func (e *Engine) IsOutboundDirect(preferredTag string) bool {
	e.mu.Lock()
	if e.macDirectLocked() {
		e.mu.Unlock()
		return true
	}
	inst := e.box
	tag := strings.TrimSpace(preferredTag)
	if tag == "" {
		tag = e.primaryTag
	}
	e.mu.Unlock()
	return coreruntime.IsOutboundDirect(inst, tag)
}

func (e *Engine) DevicePause() {
	e.mu.Lock()
	inst := e.box
	pm := e.pauseMgr
	e.mu.Unlock()
	if inst != nil {
		inst.CloseIdleConnections()
	}
	if pm != nil {
		pm.DevicePause()
	}
	debug.FreeOSMemory()
}

func (e *Engine) DeviceWake() {
	e.mu.Lock()
	pm := e.pauseMgr
	e.mu.Unlock()
	if pm != nil {
		pm.DeviceWake()
	}
}

func (e *Engine) IsNetworkPaused() bool {
	e.mu.Lock()
	pm := e.pauseMgr
	e.mu.Unlock()
	return pm != nil && pm.IsNetworkPaused()
}

func (e *Engine) IsDevicePaused() bool {
	e.mu.Lock()
	pm := e.pauseMgr
	e.mu.Unlock()
	return pm != nil && pm.IsDevicePaused()
}

func (e *Engine) ResetNetwork() {
	e.mu.Lock()
	inst := e.box
	ctx := e.ctx
	e.mu.Unlock()
	if inst == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Err() != nil {
		return
	}
	resetCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if nm := inst.Network(); nm != nil {
		nm.ResetNetwork(resetCtx)
	} else if r := inst.Router(); r != nil {
		r.ResetNetwork()
	}
	if dnsRouter := service.FromContext[adapter.DNSRouter](ctx); dnsRouter != nil {
		dnsRouter.ClearCache()
	}
	inst.CloseIdleConnections()
}

func (e *Engine) Stats() model.CoreStatsSnapshot {
	e.mu.Lock()
	running := e.box != nil
	tracker := e.tracker
	e.mu.Unlock()

	stats := model.CoreStatsSnapshot{
		Running:     running,
		MemoryBytes: coreruntime.ReadMemoryUsageBytes(),
		Goroutines:  runtime.NumGoroutine(),
		LogCount:    e.logHub.Count(),
	}
	if tracker != nil {
		pu, pd, du, dd := tracker.TotalsSplit()
		stats.ProxyUplinkTotal = pu
		stats.ProxyDownlinkTotal = pd
		stats.DirectUplinkTotal = du
		stats.DirectDownlinkTotal = dd
		stats.UplinkTotal = pu + du
		stats.DownlinkTotal = pd + dd
		stats.ActiveConnections = tracker.Count()
	}
	return stats
}

func (e *Engine) Connections() []model.ActiveConnection {
	e.mu.Lock()
	tracker := e.tracker
	e.mu.Unlock()
	if tracker == nil {
		return []model.ActiveConnection{}
	}
	return tracker.Connections()
}

func (e *Engine) DrainAppTrafficDeltas() []model.AppTrafficDelta {
	e.mu.Lock()
	tracker := e.tracker
	e.mu.Unlock()
	if tracker == nil {
		return nil
	}
	return tracker.DrainAppTrafficDeltas()
}

func (e *Engine) DrainDomainTrafficDeltas() []model.DomainTrafficDelta {
	e.mu.Lock()
	tracker := e.tracker
	e.mu.Unlock()
	if tracker == nil {
		return nil
	}
	return tracker.DrainDomainTrafficDeltas()
}

func (e *Engine) CloseConnection(id string) bool {
	e.mu.Lock()
	tracker := e.tracker
	e.mu.Unlock()
	if tracker == nil {
		return false
	}
	return tracker.CloseByID(id)
}

func (e *Engine) CloseAllConnections() {
	e.mu.Lock()
	tracker := e.tracker
	e.mu.Unlock()
	if tracker != nil {
		tracker.CloseAll()
	}
}
