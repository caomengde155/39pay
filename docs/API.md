# API 概览

> 完整 API 文档需联系 [@cmd388](https://t.me/cmd388) 获取

## 认证方式

HMAC-SHA256 签名（与微信支付/支付宝一致）

```
X-Timestamp: <unix_timestamp>
X-Nonce: <random_string>
X-Signature: HMAC-SHA256(secret, timestamp + body)
```

## 核心接口

### 收款

| 接口 | 方法 | 说明 |
|------|:---:|------|
| `/api/v1/pay` | POST | 创建支付订单 |
| `/api/v1/query` | POST | 查询订单状态 |
| `/api/v1/query-by-moid` | POST | 按商户订单号查询 |
| `/api/v1/balance` | POST | 查询余额 |
| `/api/v1/fx/quote` | POST | 获取汇率报价 |

### 代付

| 接口 | 方法 | 说明 |
|------|:---:|------|
| `/api/v1/payout` | POST | 创建代付订单 |
| `/api/v1/payout/schema` | POST | 获取代付字段模板 |
| `/api/v1/payout/query` | POST | 查询代付状态 |

### 回调

| 接口 | 方法 | 说明 |
|------|:---:|------|
| 商户 notify_url | POST | 支付成功回调 |
| `/api/withdraw/verify` | POST | 通道反查验证 |

## 支持的货币

CNY / USD / EUR / GBP / JPY / KRW / HKD / TWD / SGD / AUD / CAD / CHF / NZD / BRL / MXN / ARS / CLP / COP / PEN / INR / PKR / BDT / IDR / VND / THB / PHP / MYR / KZT / TRY / RUB / UAH / AED / SAR / ILS / NGN / KES / ZAR / EGP / SEK / NOK / DKK / PLN / CZK / HUF / USDT

## 限速

- 默认：100 请求/秒/商户
- 可按商户配置调整

## 错误码

| 码 | 说明 |
|:---:|------|
| 200 | 成功 |
| 400 | 参数错误 |
| 401 | 签名验证失败 |
| 403 | 权限不足 |
| 429 | 限速 |
| 500 | 系统错误 |
