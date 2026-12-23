//go:build integration

// Offline browser test: go test -tags integration ./xiaohongshu/ -run TestRevealQRCodeLogin
package xiaohongshu

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sinmentis/xiaohongshu-mcp-readonly/browser"
	"github.com/stretchr/testify/require"
)

const redesignedLoginPage = `<!doctype html>
<div class="xhs-adaptive-login-container">
  <button class="xhs-third-party-login-button">Continue with Google</button>
  <button class="xhs-third-party-login-button" id="qr-option">Use phone or QR code</button>
  <div class="qrcode" hidden><img class="qrcode-img" alt=""></div>
</div>
<script>
document.getElementById("qr-option").addEventListener("click", () => {
  const img = document.querySelector(".qrcode-img");
  img.src = "data:image/gif;base64,R0lGODlhAQABAAAAACw=";
  img.width = img.height = 120;
  img.parentElement.hidden = false;
});
</script>`

func TestRevealQRCodeLogin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(redesignedLoginPage))
	}))
	defer server.Close()

	b := browser.NewBrowser(true)
	defer b.Close()
	page := b.NewPage()
	defer func() {
		_ = page.Close()
	}()
	page.MustNavigate(server.URL).MustWaitLoad()

	visible, err := elementVisible(page, loginContainerSelector)
	require.NoError(t, err)
	require.True(t, visible)
	qr, err := visibleImageSource(page, initialLoginQRCodeSelector)
	require.NoError(t, err)
	require.Empty(t, qr)

	require.NoError(t, NewLogin(page).revealQRCodeLogin(context.Background()))

	qr, err = visibleImageSource(page, initialLoginQRCodeSelector)
	require.NoError(t, err)
	require.NotEmpty(t, qr)
}
