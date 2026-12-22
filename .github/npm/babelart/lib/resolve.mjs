import { createRequire } from "node:module";

const require = createRequire(import.meta.url);

// Maps a Node.js `process.platform`-`process.arch` pair to the scoped
// platform package that ships the matching prebuilt babelart binary. These are the
// only platforms babelart publishes to npm; other targets should build from source.
export const PLATFORM_PACKAGES = {
  "darwin-arm64": "@mpyw/babelart-darwin-arm64",
  "darwin-x64": "@mpyw/babelart-darwin-x64",
  "linux-arm64": "@mpyw/babelart-linux-arm64",
  "linux-x64": "@mpyw/babelart-linux-x64",
  "win32-arm64": "@mpyw/babelart-win32-arm64",
  "win32-x64": "@mpyw/babelart-win32-x64",
};

// The prebuilt binary basename inside each platform package.
export function binaryName(platform) {
  return platform === "win32" ? "babelart.exe" : "babelart";
}

// The scoped platform package name for a platform/arch, or undefined if babelart
// does not publish a prebuilt binary for it.
export function packageForPlatform(platform, arch) {
  return PLATFORM_PACKAGES[`${platform}-${arch}`];
}

// Resolves the absolute path to the prebuilt binary for the running platform.
// Throws a user-friendly error when the platform is unsupported or when the
// optional platform dependency was not installed (e.g. --no-optional, or an
// npm version that skipped it on an incompatible host).
export function resolveBinary(platform = process.platform, arch = process.arch) {
  const pkg = packageForPlatform(platform, arch);
  if (!pkg) {
    const supported = Object.keys(PLATFORM_PACKAGES).join(", ");
    throw new Error(
      `babelart: no prebuilt binary for ${platform}-${arch}.\n` +
        `Supported platforms: ${supported}.\n` +
        `Install from another source or build from source: https://github.com/mpyw/babelart`
    );
  }

  try {
    return require.resolve(`${pkg}/bin/${binaryName(platform)}`);
  } catch {
    throw new Error(
      `babelart: the platform package "${pkg}" is not installed.\n` +
        `This usually means npm skipped optionalDependencies (for example with ` +
        `--no-optional, or --ignore-scripts on an incompatible host).\n` +
        `Reinstall to fetch it: npm install @mpyw/babelart`
    );
  }
}
