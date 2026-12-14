package constant

import "time"

const (
	CacheEnvironment  = "GOCACHE"
	CacheDirectory    = "go-build"
	ActionSuffix      = "-a"
	OutputSuffix      = "-d"
	SubdirectoryForm  = "%02x"
	SubdirectoryCount = 256
	WorkPrefix        = "go-build"
	ProcessName       = "go"
)

const (
	ModuleCacheEnvironment = "GOMODCACHE"
	PathEnvironment        = "GOPATH"
	PathFolder             = "go"
	PackageFolder          = "pkg"
	ModuleFolder           = "mod"
	CacheFolder            = "cache"
	DownloadFolder         = "download"
	VersionFolder          = "@v"
	ModuleSumSuffix        = "/go.mod"
	ToolchainPath          = "golang.org/toolchain"
	ToolchainVersionForm   = "v0.0.1-go%s.%s-%s"
	ToolchainNamePrefix    = "go"
	NoRootMessage          = "no module root to read used versions from"
)

const (
	MetadataSuffix = ".info"
	ModSuffix      = ".mod"
	ZipSuffix      = ".zip"
	ZipHashSuffix  = ".ziphash"
	LockSuffix     = ".lock"
	PartialSuffix  = ".partial"
)

const (
	MarkInterval = time.Hour
	DefaultAge   = 24 * time.Hour
)

const (
	LogTrim       = "go_cache_trim"
	LogCacheEntry = "cache_entry"
	LogCacheByte  = "cache_byte"
	LogWorkFolder = "work_folder"
	LogWorkByte   = "work_byte"
)

const (
	LogModuleTrim   = "module_cache_trim"
	LogModuleFolder = "module_folder"
	LogModuleByte   = "module_byte"
	LogDownloadFile = "download_file"
	LogDownloadByte = "download_byte"
)
