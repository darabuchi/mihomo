package outbound

import "sync/atomic"

// NetworkStatus 是组网出口（Tailscale / ZeroTier）的登录与授权状态，
// 经 SetNetworkStatusHook 登记的回调交给宿主，宿主据此在界面显示登录网址或待授权。
type NetworkStatus struct {
	Kind    string // NetworkKind* 之一
	Name    string // 出口名（配置里的 name）
	State   string // NetworkState* 常量之一
	AuthURL string // 需要用户打开的登录网址；无则为空
	Message string // 原始说明（英文，来自底层库或日志同款文案）
}

const (
	NetworkKindTailscale = "tailscale"
	NetworkKindZeroTier  = "zerotier"
)

const (
	NetworkStateStarting         = "starting"           // 后端启动中，尚无登录结论
	NetworkStateNeedsLogin       = "needs-login"        // Tailscale 未登录（AuthURL 为登录网址）
	NetworkStateNeedsMachineAuth = "needs-machine-auth" // Tailscale 已登录，待管理员批准设备
	NetworkStateRunning          = "running"            // 已在线 / 配置已下发
	NetworkStateStopped          = "stopped"            // Tailscale 后端已停止
	NetworkStateAccessDenied     = "access-denied"      // ZeroTier 待 Central 授权（或被拒）
	NetworkStateAuthRequired     = "auth-required"      // ZeroTier SSO 网络需登录（AuthURL 为登录网址）
	NetworkStateNotFound         = "not-found"          // ZeroTier 网络不存在或控制器不支持
	NetworkStateLeft             = "left"               // ZeroTier 网络已离开
)

var networkStatusHook atomic.Pointer[func(NetworkStatus)]

// SetNetworkStatusHook 登记状态回调（进程内唯一，后登记覆盖；nil 清除）。
// 回调在出口内部 goroutine 同步调用，必须非阻塞且不得回调出口。
func SetNetworkStatusHook(fn func(NetworkStatus)) {
	if fn == nil {
		networkStatusHook.Store(nil)
		return
	}
	networkStatusHook.Store(&fn)
}

func reportNetworkStatus(s NetworkStatus) {
	if p := networkStatusHook.Load(); p != nil {
		(*p)(s)
	}
}
