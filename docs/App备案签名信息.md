# App 备案签名信息（工信部 ICP 备案用）

> 生成时间：2026-08-21。签名指纹（MD5/SHA1/SHA256/公钥）由**签名证书**决定，
> 与包名无关——只要继续用同一云端证书（DCloud `package.keystore`）打包，以下值不变。

## 最美电子证件照（photo-idphoto）

| 项目 | 值 |
|---|---|
| App 包名 | `cn.super.haomei`（2026-08-21 由 `cn.haomei.photo` 变更，见 manifest.json / infra/apps.sh） |
| DCloud appid | `__UNI__2FA0409` |
| **签名 MD5**（备案填这个，已去冒号） | `3F0BD4A4302191AD463CFA9FBCE470E6` |
| 签名 MD5（原始带冒号格式） | `3F:0B:D4:A4:30:21:91:AD:46:3C:FA:9F:BC:E4:70:E6` |
| SHA1 | `E1ABE1059ED491C6497F0AB87E3904B7A1B66FD6` |
| SHA256 | `2EEB9CA4D9DEB5D84913C7F09C16334EAE9A4DE698A117F6BC3EBCAD1CC04873` |
| 签名算法 | SHA256withRSA，2048 位 RSA，自签名 |
| 证书有效期 | 2026-07-26 ~ 2126-07-02 |

### 公钥（备案"公钥"栏）

去头尾/换行的 Base64 串（大多数备案系统要这种）：

```
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAmqa26lCwLmNzGJugwU0zNWcrjFP3v1R/nh3sCZC/NYdhOQooroLhB8WD3wnlMaYuIDrsjeQ+HVjoROQfPlSqXx8T30o6xL0NFmEXsV/c3F2lj/uxPnw10DWJUtGP591XFHuXJlHEqP2EMp04seHFms+jaFzz0mCUNHOoTXNYoh1eejx91cj1PhVCA6XZotCFc69Ct4yUv2pXYO6nDlPiFLGI6zRy6GnJVXo3TRy4nwnLgpaqpFFoB//YIupiGIrhMVnUDyx1w6zxRq1BLTGFzgX30gdM2M253iUzcfjw5wG1BkgxbuUXHzgCD7lsqAlzktly1G1JqYmJQRDA+95/cQIDAQAB
```

完整 PEM 格式（少数系统要这种）：

```
-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAmqa26lCwLmNzGJugwU0z
NWcrjFP3v1R/nh3sCZC/NYdhOQooroLhB8WD3wnlMaYuIDrsjeQ+HVjoROQfPlSq
Xx8T30o6xL0NFmEXsV/c3F2lj/uxPnw10DWJUtGP591XFHuXJlHEqP2EMp04seHF
ms+jaFzz0mCUNHOoTXNYoh1eejx91cj1PhVCA6XZotCFc69Ct4yUv2pXYO6nDlPi
FLGI6zRy6GnJVXo3TRy4nwnLgpaqpFFoB//YIupiGIrhMVnUDyx1w6zxRq1BLTGF
zgX30gdM2M253iUzcfjw5wG1BkgxbuUXHzgCD7lsqAlzktly1G1JqYmJQRDA+95/
cQIDAQAB
-----END PUBLIC KEY-----
```

## 重要提醒

1. **备案/检测用的 APK 必须用新包名重新打包**：`dist/superapp/www/download/photo/app.apk`
   目前还是旧包名 `cn.haomei.photo` 打的。本机 HBuilderX 已登录状态下：
   ```bash
   ./scripts/deploy.sh pack-apk          # 云打包（包名从 infra/apps.sh 读）
   ./scripts/deploy.sh upload-download   # 发布下载页
   ```
2. **改包名 = 应用市场新应用**：华为等市场已上架的 `cn.haomei.photo` 不能被
   `cn.super.haomei` 覆盖升级，老用户收不到更新；需按新应用提交。
3. **签名证书务必保管好**：`apps/photo-idphoto/client-uniapp/dist/cache/cloudcertificate/package.keystore`
   （dist/ 已 gitignore，不在仓库里）。证书丢失 = MD5/公钥全变 = 备案信息作废、
   应用市场无法更新。

## 怎么重新提取（换证书/换 APK 后复查用）

```bash
# 直接从 APK 提取（无需 keystore 密码）
keytool -printcert -jarfile dist/superapp/www/download/photo/app.apk   # SHA1/SHA256

# MD5 与公钥：解出 META-INF 下的证书再算
unzip -o dist/superapp/www/download/photo/app.apk "META-INF/*.RSA" -d /tmp/apksig
openssl pkcs7 -inform DER -in /tmp/apksig/META-INF/CERT.RSA -print_certs -out /tmp/apksig/cert.pem
openssl x509 -noout -fingerprint -md5 -in /tmp/apksig/cert.pem   # MD5
openssl x509 -in /tmp/apksig/cert.pem -pubkey -noout             # 公钥 PEM
```

## 其余 5 个 App

包名：`cn.superapp.incense` / `cn.superapp.health` / `cn.superapp.spin` /
`cn.superapp.gibberish` / `cn.superapp.zodiac`（见 `infra/apps.sh`）。
如用同一 DCloud 账号的云端证书打包，签名 MD5/公钥与上表相同；备案前用上面的
命令对各自的 `dist/superapp/www/download/<slug>/app.apk` 复核一遍即可。
