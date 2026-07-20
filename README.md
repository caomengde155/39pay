<h1 align="center">三九支付系统</h1>
<h3 align="center">全球收付一体 · 四方支付系统</h3>
<h4 align="center">Go 极速 · 安全第一 · 随时响应 · 出事敢扛</h4>

<p align="center">
  <a href="https://t.me/Dj95555"><img src="https://img.shields.io/badge/TG-频道-Dj95555-2AABEE?style=for-the-badge&logo=telegram" alt="Telegram"></a>
  <a href="https://t.me/cmd388"><img src="https://img.shields.io/badge/TG-客服-cmd388-00d4aa?style=for-the-badge&logo=telegram" alt="Telegram"></a>
  <img src="https://img.shields.io/badge/Go-170K+_行代码-00ADD8?style=for-the-badge&logo=go" alt="Go">
  <img src="https://img.shields.io/badge/API-740+_接口-00d4aa?style=for-the-badge" alt="API">
  <img src="https://img.shields.io/badge/通道-57国_已接入-ffd700?style=for-the-badge" alt="Countries">
</p>

<p align="center">
  <strong>做支付，不是比谁便宜，是比谁靠谱。三九支付，靠谱到底。</strong>
</p>

---

## 📌 这是什么

**三九集团旗下 · 三九支付系统** —— 从底层代码一行行写出来的全球收付一体四方支付系统。

不是皮包公司，不是代理倒卖，不是套壳组装。

| 数据 | 说明 |
|:---:|------|
| **170,000+** | 行 Go 源码，真金白银写出来的 |
| **740+** | 个 API 接口，商户入驻到资金结算全链路 |
| **88+** | 条全球通道已对接上线 |
| **57** | 国通道已接入，开户即享现成通道资源 |
| **452** | 次数据库迭代，持续打磨 |
| **200+** | 国家收付覆盖 |

> 📋 **[57国通道覆盖清单](CHANNELS.md)** —— 每个国家的收款/代付方式详情

---

## 🔥 为什么选三九？

### 1. Go 语言扛得住高并发

高峰期 1 万笔订单同时涌入，你的系统扛得住吗？

| 语言 | 同时处理订单数 | 内存/订单 | 4GB 机器 |
|:---:|:---:|:---:|:---:|
| **Go (我们)** | **100万+** | **2KB** | **1,000,000+ 笔** |
| Java | ~4,000 | 1MB | ~4,000 笔 |
| Node.js | ~1万 | 可变 | ~10,000 笔 |
| Python | ~150 | 10-30MB | ~150 笔 |
| PHP | ~500 | 8MB | ~500 笔 |

> **不是通道不行，是语言扛不住。** Go 100 万容量，1 万笔才用了 1%，稳如磐石。

### 2. Cloudflare WAF + 8 层安全防护

- **Cloudflare WAF**：DDoS 209+ Tbps 防护、OWASP Top 10 规则、Bot 管理、CDN 300+ 节点
- **HMAC-SHA256 签名** + Nonce 防重放
- **4 级登录限流** + Google 二次验证
- **IP 白名单** + 自动黑名单永久封禁
- **bcrypt 密码哈希** + AES-256-GCM 通道密钥加密
- **7 国证件校验**（CPF/CNPJ/CLABE/IBAN/NUBAN/Routing/NIT）
- **全链路审计日志**，查得到追得回

> **攻击者连门都摸不到。**

### 3. 智能路由 · 每笔交易自动选最优通道

不是简单轮询，是 **10 因子加权评分系统**：

- 💰 利润优先 · 📈 成功率追踪 · ❄️ 弹性冷却 · 💳 信用额度感知
- 📊 金额分桶 · ⏱️ 轮询加权 · 🎯 商户偏好 · 还有 3 个因子

> **你睡觉的时候，系统在帮你赚钱。**

### 4. 代付反查 · 钱出去之前先验真

- **双向反查**：平台→商户确认（防伪造）+ 通道→平台确认（防重复）
- **主动查单**：回调丢失？60 秒自动扫描，主动向通道查真实状态，自动补单入账
- **失败自动重分配**：通道拒绝→进重分配池→换备用通道→费率自动重算

> **每一笔代付，都盯到到位为止。**

---

## 🌍 全球收付覆盖

### 收款方式

| 地区 | 支付方式 |
|------|---------|
| 🇨🇳 中国 | 微信支付 / 支付宝 / 数字人民币 / 银联 |
| 🇧🇷 巴西 | PIX / Boleto |
| 🇮🇳 印度 | UPI / RuPay |
| 🇮🇩 印尼 | QRIS / VA / OVO / DANA / GoPay / ShopeePay |
| 🇻🇳 越南 | QR / MoMo / ZaloPay / VNPay |
| 🇹🇭 泰国 | PromptPay / QR / TrueMoney |
| 🇵🇭 菲律宾 | GCash / Maya / QR PH |
| 🇲🇾 马来西亚 | DuitNow / FPX / Touch'n Go / GrabPay |
| 🇲🇽 墨西哥 | SPEI / OXXO |
| 🇨🇴 哥伦比亚 | PSE / Efecty |
| 🇺🇸 美国 | Card / ACH |
| 🇭🇰 香港 | FPS / 银行转账 |
| 🇪🇺 欧洲 | SEPA / iDEAL / Sofort / Bancontact / BLIK |
| 🇳🇬 尼日利亚 | Bank Transfer / USSD |
| 🇪🇬 埃及 | Fawry / Aman |
| 🇹🇷 土耳其 | 卡 / QR |
| 🇸🇦 中东 | mada / STC Pay |
| 🌐 全球 | Visa / Mastercard / 银联 / Apple Pay / PayPal |

### 代付方式

银行转账 / PIX / UPI / GCash / OVO / DANA / PromptPay / PayMaya / DuitNow / M-Pesa / Mobile Money / USDT(TRC20/ERC20) / USDC / PYUSD —— **57国本地代付，开户即用**

### 货币支持（57种 · 六大区域全覆盖）

**美洲（10国）**：USD / CAD / MXN / BRL / ARS / CLP / COP / CRC / PAB / PEN

**欧洲（11国）**：EUR / GBP / CHF / DKK / SEK / NOK / CZK / PLN / HUF / RON / BGN

**亚太（14国）**：JPY / KRW / TWD / HKD / SGD / THB / MYR / IDR / PHP / VND / INR / PKR / AUD / NZD

**中东（4国）**：AED / OMR / ILS / TRY

**中亚（2国）**：KZT / KGS

**非洲（13国）**：ZAR / NGN / GHS / KES / TZS / UGX / RWF / MWK / BWP / ZMW / CDF / XAF / XOF

**加密货币（3种）**：USDT (TRC20/ERC20) / USDC (ERC20/Polygon) / PYUSD (ERC20)

> **57种货币自动识别，每种货币背后都有对应的本地通道已接入。新商户开户即享现成通道资源，无需自行对接。**

---

## 🛠️ 更多硬核实力

| 功能 | 说明 |
|------|------|
| 🤖 AI 文档分析器 | AI 读通道文档自动生成对接配置，别人一周我们 2 小时 |
| 📊 五维实时对账 | 平台账/通道账/商户账/银行账/缓存账交叉验证，差一分钱当天知道 |
| ♻️ 通道自动降级+恢复 | 挂了自动切，恢复了自动加回来，凌晨三点不用起来 |
| 🛡️ 幂等性防重复出款 | 同一笔请求打多少次只执行一次，网络再抖也不多打一分 |
| 🔐 AES-256 密钥加密 | 通道密钥加密存储，数据库被拖库也解不开 |
| 🏷️ 白标品牌运营 | 一套系统多品牌独立运营，独立域名/Logo/配色 |
| 📡 WebSocket 实时推送 | 后台数据自动刷新不用 F5 |
| 🗄️ 数据库月分区 | 5 张大表按月分区，跑十年一样快 |
| 📋 一键 XLSX 导出 | 财务报表一键导出 Excel，会计直接用 |
| 📤 事件 Outbox 防丢 | 服务器重启通知不丢，所有通知自动重试 |
| 🏪 收银台页面 | 一个链接就是一个收款柜台，不用开发前端 |
| 📱 TG MiniApp | 手机管全球生意，TG 内直接操作支付业务 |

---

## 🔐 加密方式 · 为什么不用普通 MD5？

| 算法 | 安全等级 | 说明 |
|------|:---:|------|
| MD5（普通） | ❌ | 128位、无密钥、可碰撞、可彩虹表破解 |
| **HMAC-SHA256（我们用）** | ✅ | 256位、带密钥、防篡改、防重放、防伪造 |
| RSA-SHA256 | 🏦 | 非对称加密，银行通道专用 |
| RSA 私钥加密 | 🔒 | 敏感数据加密传输 |

> 不管对接哪个国家的通道，加密方式都已内置，不需要额外开发。

---

## 📦 包网无缝对接 · 改个 IP 搞定全球

不管你之前用**哪个系统**，商户只需**改个 IP** 就能无感切换成三九系统。

**以前**：代收一套、代付一套、国内一套、巴西一套、每个国家一套系统，维护到崩溃

**现在**：代收代付一套搞定，全球 200+ 国家一套搞定，**选择三九，搞定全球**

---

## 💰 资金赔付承诺

> **因系统原因导致的损失，三九集团全权负责到底**
> **损失多少，赔付多少，一分不少 · 说到做到**

- ✓ 通道异常 / 系统漏洞 / 安全事故导致资金损失 → 全额赔付
- ✓ 24h 响应 · 72h 核实 · 7 天赔付到账
- ✓ 链上公示赔付基金池 · 第三方托管

---

## 🚀 5 分钟对接

```bash
# 1. 注册商户 → 拿到 mch_id + secret

# 2. 下单
curl -X POST https://api.39pay.com/api/v1/pay \
  -H "Content-Type: application/json" \
  -H "X-Timestamp: 1690000000" \
  -H "X-Nonce: a1b2c3d4e5" \
  -H "X-Signature: <HMAC-SHA256>" \
  -d '{"mch_id":"M001","amount":1000,"currency":"USD","order_id":"ord_001"}'

# 3. 查询
curl -X POST https://api.39pay.com/api/v1/query \
  -H "X-Signature: <HMAC-SHA256>" \
  -d '{"mch_id":"M001","pay_order_id":"pay_xxx"}'

# 4. 查余额
curl -X POST https://api.39pay.com/api/v1/balance \
  -H "X-Signature: <HMAC-SHA256>" \
  -d '{"mch_id":"M001"}'
```

> HMAC-SHA256 签名 = 跟微信支付/支付宝一样，零学习成本

---

## 📸 系统截图

> 截图目录：[`screenshots/`](./screenshots) — 持续更新中

| 截图 | 说明 |
|------|------|
| 管理后台仪表盘 | 实时交易量、通道成功率、资金概览 |
| 智能路由引擎 | 10 因子评分、通道选择可视化 |
| TG MiniApp | 手机端管理后台 |
| 代付反查 | 双向验证流程 |
| 安全中心 | 8 层防护状态面板 |

---

## 🤝 诚招代理

| 代理类型 | 你出什么 | 我们出什么 |
|---------|---------|-----------|
| 通道代理 | 上游通道 | 系统 + 商户体系 |
| 商户代理 | 商户客户 | 系统 + 技术支持 |
| 区域代理 | 市场拓展 | 产品 + 培训 |
| 技术代理 | 本地化部署 | 核心系统 |

> 不管你有什么资源，我们都能找到合作方式。**有资源？来谈！**

---

## 📞 联系我们

| 渠道 | 地址 |
|------|------|
| TG 频道 | [@Dj95555](https://t.me/Dj95555) |
| TG 客服 | [@cmd388](https://t.me/cmd388) |
| 响应时间 | 7×24，@ 即回 |

---

## 📄 License

本项目采用 Apache 2.0 协议。商业友好，可自由使用。

> ⚠️ 本仓库为 **宣传展示仓库**，包含系统介绍、架构文档、对接示例。完整系统源码为商业闭源，如需商用请联系 TG。

---

<p align="center">
  <strong>三九集团 · 三九支付系统</strong><br>
  全球收付一体 · Go 极速 · 安全第一 · 随时响应<br><br>
  <strong style="color:#00d4aa">通道多 · 系统稳 · 找得到人 · 出事敢扛</strong><br><br>
  <em>"做支付，不是比谁便宜，是比谁靠谱。你多花的那点费用，买的是睡个安稳觉。"</em>
</p>
