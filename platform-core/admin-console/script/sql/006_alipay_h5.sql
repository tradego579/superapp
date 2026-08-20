-- 支付宝官方 H5（手机网站支付）渠道
INSERT INTO pay_channels (name, code, channel_type, config, fee_rate, status, sort)
SELECT
  '支付宝官方H5',
  'alipay',
  'alipay',
  '{"product":"wap_pay","productCode":"QUICK_WAP_WAY","signType":"RSA2","gateway":"https://openapi.alipay.com/gateway.do","notifyURL":"https://www.dogxfast.com/api/v1/pay/notify/alipay","returnURL":"https://www.dogxfast.com/a/photo/pay/return","quitURL":"https://www.dogxfast.com/a/photo/","sandbox":true,"appId":"","privateKey":"","alipayPublicKey":"","pid":""}'::jsonb,
  0, 1, 20
WHERE NOT EXISTS (SELECT 1 FROM pay_channels WHERE code = 'alipay');
