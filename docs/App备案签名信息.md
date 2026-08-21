# App 备案签名信息（工信部 ICP 备案用）

> 生成时间：2026-08-21。签名指纹（MD5/SHA1/SHA256/公钥）由**签名证书**决定，
> 与包名无关——只要继续用同一云端证书（DCloud `package.keystore`）打包，以下值不变。

## 最美电子证件照（photo-idphoto）

| 项目 | 值 |
|---|---|
| App 包名 | `cn.superapp.haomei`（2026-08-21 由 `cn.haomei.photo` 变更，见 manifest.json / infra/apps.sh。注意：不能用 `cn.super.haomei`——`super` 是 Java 关键字，Android namespace 非法，云打包会报 "Namespace is not a valid Java package name"） |
| DCloud appid | `__UNI__2FA0409` |
| **签名 MD5**（备案填这个，已去冒号） | `3F0BD4A4302191AD463CFA9FBCE470E6` |
| 签名 MD5（原始带冒号格式） | `3F:0B:D4:A4:30:21:91:AD:46:3C:FA:9F:BC:E4:70:E6` |
| SHA1 | `E1ABE1059ED491C6497F0AB87E3904B7A1B66FD6` |
| SHA256 | `2EEB9CA4D9DEB5D84913C7F09C16334EAE9A4DE698A117F6BC3EBCAD1CC04873` |
| 签名算法 | SHA256withRSA，2048 位 RSA，自签名 |
| 证书有效期 | 2026-07-26 ~ 2126-07-02 |

### 公钥（备案"公钥"栏：格式为一串数字或十六进制字符串）

**填这个**——证书 RSA 公钥模数的十六进制串（512 位，无冒号无空格）：

```
9AA6B6EA50B02E6373189BA0C14D3335672B8C53F7BF547F9E1DEC0990BF358761390A28AE82E107C583DF09E531A62E203AEC8DE43E1D58E844E41F3E54AA5F1F13DF4A3AC4BD0D166117B15FDCDC5DA58FFBB13E7C35D0358952D18FE7DD57147B972651C4A8FD84329D38B1E1C59ACFA3685CF3D260943473A84D7358A21D5E7A3C7DD5C8F53E154203A5D9A2D08573AF42B78C94BF6A5760EEA70E53E214B188EB3472E869C9557A374D1CB89F09CB8296AAA4516807FFD822EA62188AE13159D40F2C75C3ACF146AD412D3185CE05F7D2074CD8CDB9DE253371F8F0E701B50648316EE5171F38020FB96CA8097392D972D46D49A989894110C0FBDE7F71
```

提取命令：`openssl x509 -in cert.pem -noout -modulus | cut -d= -f2`
（cert.pem 从 APK 的 META-INF/*.RSA 解出，见文末「怎么重新提取」）。

如果平台校验不通过（少数系统要 Base64 公钥），备选——去头尾/换行的 Base64 串：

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

**重要：5 个 App 各自是独立的云端证书（DCloud 按 appid 一证一签），
签名 MD5/公钥与本文档的证件照证书都不同，不能套用。** 各 App 的备案信息
已分别提取成独立文档（2026-08-21，从各自已发布 APK 提取并核对包名）：

| App | 包名 | 备案文档 |
|---|---|---|
| 上柱香许愿助手 | `cn.superapp.incense` | [备案签名/incense-wish.md](./备案签名/incense-wish.md) |
| 健康记录仪 | `cn.superapp.health` | [备案签名/health-recorder.md](./备案签名/health-recorder.md) |
| 大转盘小决定 | `cn.superapp.spin` | [备案签名/spin-decide.md](./备案签名/spin-decide.md) |
| 胡言乱语生成器 | `cn.superapp.gibberish` | [备案签名/gibberish-gen.md](./备案签名/gibberish-gen.md) |
| 星座运势大全 | `cn.superapp.zodiac` | [备案签名/zodiac-fortune.md](./备案签名/zodiac-fortune.md) |
