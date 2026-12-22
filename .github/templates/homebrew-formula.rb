class Babelart < Formula
  desc "Turn images into search queries that draw them in the Library of Babel"
  homepage "https://github.com/mpyw/babelart"
  license "MIT"
  version "${VERSION}"

  on_macos do
    on_arm do
      url "https://github.com/mpyw/babelart/releases/download/v${VERSION}/babelart_${VERSION}_darwin_arm64.tar.gz"
      sha256 "${SHA256_DARWIN_ARM64}"
    end
    on_intel do
      url "https://github.com/mpyw/babelart/releases/download/v${VERSION}/babelart_${VERSION}_darwin_amd64.tar.gz"
      sha256 "${SHA256_DARWIN_AMD64}"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/mpyw/babelart/releases/download/v${VERSION}/babelart_${VERSION}_linux_arm64.tar.gz"
      sha256 "${SHA256_LINUX_ARM64}"
    end
    on_intel do
      url "https://github.com/mpyw/babelart/releases/download/v${VERSION}/babelart_${VERSION}_linux_amd64.tar.gz"
      sha256 "${SHA256_LINUX_AMD64}"
    end
  end

  def install
    bin.install "babelart"
  end

  test do
    system bin/"babelart", "--version"
  end
end
