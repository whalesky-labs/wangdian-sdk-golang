# 旺店通旗舰版接口索引

190 个公开接口。`page` 表示分页，`call` 表示普通调用，`-` 表示该版本未匹配到同名方法。PHP、Python、C#、Java 列记录官方 SDK 的声明或示例。旧版 PHP 列记录原有封装的调用方式。

## aftersales

| 官网 | 方法 | 用途 | 调用 | PHP | Python | C# | Java | 旧版 PHP |
|---|---|---|---|---|---|---|---|---|
| [aftersales.refund.RawRefund.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=aftersales.refund.RawRefund.upload) | `Aftersales.RefundRawRefundUpload` | 原始退款单推送 | call | call | call | call | call | call |
| [aftersales.refund.Refund.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=aftersales.refund.Refund.search) | `Aftersales.RefundRefundSearch` | 退换单查询 | page | page | page | page | page | page |
| [aftersales.refund.Refund.searchHistory](https://open.wangdian.cn/qjb/open/apidoc/doc?path=aftersales.refund.Refund.searchHistory) | `Aftersales.RefundRefundSearchHistory` | 历史退换单查询 | page | page | page | page | page | page |
| [aftersales.refund.RawRefund.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=aftersales.refund.RawRefund.search) | `Aftersales.RefundRawRefundSearch` | 原始退款单查询 | page | page | page | page | page | - |
| [aftersales.refund.RawRefund.upload2](https://open.wangdian.cn/qjb/open/apidoc/doc?path=aftersales.refund.RawRefund.upload2) | `Aftersales.RefundRawRefundUpload2` | 原始退款单推送2 | call | call | call | call | call | - |
| [aftersales.refund.RawRefund.searchHistory](https://open.wangdian.cn/qjb/open/apidoc/doc?path=aftersales.refund.RawRefund.searchHistory) | `Aftersales.RefundRawRefundSearchHistory` | 历史原始退款单查询 | page | page | page | page | page | - |
| [aftersales.refund.Refund.getRefundMergedLog](https://open.wangdian.cn/qjb/open/apidoc/doc?path=aftersales.refund.Refund.getRefundMergedLog) | `Aftersales.RefundRefundGetRefundMergedLog` | 被合并退换单查询 | page | page | page | page | page | - |

## composite

| 官网 | 方法 | 用途 | 调用 | PHP | Python | C# | Java | 旧版 PHP |
|---|---|---|---|---|---|---|---|---|
| [composite.Composite.checkOrderByApi](https://open.wangdian.cn/qjb/open/apidoc/doc?path=composite.Composite.checkOrderByApi) | `Composite.CompositeCheckOrderByApi` | 综合审核接口 | call | call | call | call | call | - |

## finance

| 官网 | 方法 | 用途 | 调用 | PHP | Python | C# | Java | 旧版 PHP |
|---|---|---|---|---|---|---|---|---|
| [finance.invoice.InvoiceOrder.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=finance.invoice.InvoiceOrder.search) | `Finance.InvoiceInvoiceOrderSearch` | 发票信息查询 | page | page | page | page | page | - |
| [finance.invoice.InvoiceOrder.updateInvoice](https://open.wangdian.cn/qjb/open/apidoc/doc?path=finance.invoice.InvoiceOrder.updateInvoice) | `Finance.InvoiceInvoiceOrderUpdateInvoice` | 发票信息更新 | call | call | call | call | call | - |
| [finance.RawPayment.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=finance.RawPayment.search) | `Finance.RawPaymentSearch` | 平台账单查询 | page | page | page | page | page | page |
| [finance.RawPayment.push](https://open.wangdian.cn/qjb/open/apidoc/doc?path=finance.RawPayment.push) | `Finance.RawPaymentPush` | 平台账单推送 | call | call | call | call | call | call |
| [finance.AlipayAccountCheck.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=finance.AlipayAccountCheck.search) | `Finance.AlipayAccountCheckSearch` | 平台对账单查询 | page | page | page | page | page | - |
| [finance.Payment.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=finance.Payment.search) | `Finance.PaymentSearch` | 收付款单查询 | page | page | page | page | page | - |
| [finance.settle.process.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=finance.settle.process.search) | `Finance.SettleProcessSearch` | 生产结算单查询 | page | - | - | - | - | - |
| [finance.settle.Purchase.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=finance.settle.Purchase.search) | `Finance.SettlePurchaseSearch` | 采购结算单查询 | page | page | page | page | page | page |
| [finance.settle.Purchase.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=finance.settle.Purchase.upload) | `Finance.SettlePurchaseUpload` | 创建采购结算单 | call | call | call | call | call | - |
| [finance.settle.PurchaseReturn.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=finance.settle.PurchaseReturn.upload) | `Finance.SettlePurchaseReturnUpload` | 创建采购退货结算单 | call | call | call | call | call | - |
| [finance.settle.PurchaseReturn.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=finance.settle.PurchaseReturn.search) | `Finance.SettlePurchaseReturnSearch` | 采购退货结算单查询 | page | - | - | - | - | - |
| [finance.StockCost.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=finance.StockCost.search) | `Finance.StockCostSearch` | 存货成本查询 | page | page | page | page | page | page |
| [finance.settle.Transfer.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=finance.settle.Transfer.search) | `Finance.SettleTransferSearch` | 调拨结算查询 | page | page | page | page | page | page |
| [finance.settle.OtherIn.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=finance.settle.OtherIn.upload) | `Finance.SettleOtherInUpload` | 其它入库业务结算单创建 | call | call | call | call | call | - |
| [finance.settle.Logistics.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=finance.settle.Logistics.search) | `Finance.SettleLogisticsSearch` | 电子面单号查询 | page | - | - | - | - | - |

## goods

| 官网 | 方法 | 用途 | 调用 | PHP | Python | C# | Java | 旧版 PHP |
|---|---|---|---|---|---|---|---|---|
| [goods.Goods.push](https://open.wangdian.cn/qjb/open/apidoc/doc?path=goods.Goods.push) | `Goods.GoodsPush` | 货品推送 | call | call | call | call | call | call |
| [goods.Suite.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=goods.Suite.search) | `Goods.SuiteSearch` | 组合装查询 | page | page | page | page | page | page |
| [goods.Goods.queryWithSpec](https://open.wangdian.cn/qjb/open/apidoc/doc?path=goods.Goods.queryWithSpec) | `Goods.GoodsQueryWithSpec` | 货品档案查询 | page | page | page | page | page | page |
| [goods.ApiGoods.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=goods.ApiGoods.search) | `Goods.ApiGoodsSearch` | 平台货品查询 | page | page | page | page | page | page |
| [goods.ApiGoods.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=goods.ApiGoods.upload) | `Goods.ApiGoodsUpload` | 平台货品推送 | call | call | call | call | call | - |
| [goods.GoodsClass.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=goods.GoodsClass.search) | `Goods.GoodsClassSearch` | 货品分类查询 | page | page | page | page | page | - |
| [goods.GoodsBrand.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=goods.GoodsBrand.search) | `Goods.GoodsBrandSearch` | 品牌查询 | page | page | page | page | page | - |
| [goods.Suite.upload2](https://open.wangdian.cn/qjb/open/apidoc/doc?path=goods.Suite.upload2) | `Goods.SuiteUpload2` | 组合装创建/更新 | call | call | call | call | call | - |
| [goods.Category.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=goods.Category.search) | `Goods.CategorySearch` | 平台类目查询 | page | page | page | page | page | - |
| [goods.Goods.batchPush](https://open.wangdian.cn/qjb/open/apidoc/doc?path=goods.Goods.batchPush) | `Goods.GoodsBatchPush` | 货品批量推送 | call | call | call | call | call | - |
| [goods.Barcode.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=goods.Barcode.upload) | `Goods.BarcodeUpload` | 条码上传 | call | call | call | call | call | - |
| [goods.Goods.push2](https://open.wangdian.cn/qjb/open/apidoc/doc?path=goods.Goods.push2) | `Goods.GoodsPush2` | 货品推送2 | call | call | call | call | call | - |
| [goods.GoodsClass.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=goods.GoodsClass.upload) | `Goods.GoodsClassUpload` | 新建分类 | call | - | - | - | call | - |
| [goods.GoodsBrand.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=goods.GoodsBrand.upload) | `Goods.GoodsBrandUpload` | 货品品牌新建/更新 | call | call | call | call | call | - |

## process

| 官网 | 方法 | 用途 | 调用 | PHP | Python | C# | Java | 旧版 PHP |
|---|---|---|---|---|---|---|---|---|
| [process.Bom.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=process.Bom.upload) | `Process.BOMUpload` | 物料清单推送 | call | call | call | call | call | - |
| [process.Process.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=process.Process.upload) | `Process.ProcessUpload` | 生产单推送 | call | call | call | call | call | - |
| [process.Process.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=process.Process.search) | `Process.ProcessSearch` | 生产单查询 | page | page | page | page | page | - |
| [process.Bom.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=process.Bom.search) | `Process.BOMSearch` | 物料清单查询 | page | page | page | page | page | - |

## purchase

| 官网 | 方法 | 用途 | 调用 | PHP | Python | C# | Java | 旧版 PHP |
|---|---|---|---|---|---|---|---|---|
| [purchase.ProviderGoods.queryDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.ProviderGoods.queryDetail) | `Purchase.ProviderGoodsQueryDetail` | 供应商货品查询 | page | page | page | page | page | page |
| [purchase.PurchaseReturn.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.PurchaseReturn.queryWithDetail) | `Purchase.PurchaseReturnQueryWithDetail` | 采购退货单及明细查询 | page | page | page | page | page | page |
| [purchase.PurchaseReturn.cancelOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.PurchaseReturn.cancelOrder) | `Purchase.PurchaseReturnCancelOrder` | 采购退货单取消 | call | call | call | call | call | - |
| [purchase.PurchaseReturn.createOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.PurchaseReturn.createOrder) | `Purchase.PurchaseReturnCreateOrder` | 采购退货单新建 | call | call | call | call | call | call |
| [purchase.PurchaseOrder.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.PurchaseOrder.queryWithDetail) | `Purchase.PurchaseOrderQueryWithDetail` | 采购单及明细查询 | page | page | page | page | page | - |
| [purchase.PurchaseOrder.createOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.PurchaseOrder.createOrder) | `Purchase.PurchaseOrderCreateOrder` | 采购单新建 | call | call | call | call | call | call |
| [purchase.PurchaseOrder.cancelOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.PurchaseOrder.cancelOrder) | `Purchase.PurchaseOrderCancelOrder` | 采购单取消 | call | call | call | call | call | call |
| [purchase.PurchaseOrder.pending](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.PurchaseOrder.pending) | `Purchase.PurchaseOrderPending` | 采购单停止等待 | call | call | call | call | call | call |
| [purchase.PurchaseReturn.pending](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.PurchaseReturn.pending) | `Purchase.PurchaseReturnPending` | 采购退货单停止等待 | call | call | call | call | call | call |
| [purchase.ProviderGoods.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.ProviderGoods.upload) | `Purchase.ProviderGoodsUpload` | 供应商货品推送 | call | call | call | call | call | - |
| [purchase.PurchaseOrder.updatePurchaseInfo](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.PurchaseOrder.updatePurchaseInfo) | `Purchase.PurchaseOrderUpdatePurchaseInfo` | 采购单标记更新 | call | call | call | call | call | - |
| [purchase.PurchaseApply.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.PurchaseApply.upload) | `Purchase.PurchaseApplyUpload` | 采购申请单创建 | call | call | call | call | call | - |
| [purchase.PurchaseApply.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.PurchaseApply.search) | `Purchase.PurchaseApplySearch` | 采购申请单查询 | page | page | page | page | page | - |
| [purchase.PurchaseReturn.batchCancelOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.PurchaseReturn.batchCancelOrder) | `Purchase.PurchaseReturnBatchCancelOrder` | 采购退货批量取消 | call | call | call | call | call | - |
| [purchase.PurchaseOrder.cancelByType](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.PurchaseOrder.cancelByType) | `Purchase.PurchaseOrderCancelByType` | 采购单取消（新） | call | call | call | call | call | - |
| [purchase.PurchaseApply.cancelForApi](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.PurchaseApply.cancelForApi) | `Purchase.PurchaseApplyCancelForApi` | 采购申请单取消 | call | call | call | call | call | - |
| [purchase.PurchaseApply.stopForApi](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.PurchaseApply.stopForApi) | `Purchase.PurchaseApplyStopForApi` | 采购申请单停止引用 | call | call | call | call | call | - |
| [purchase.StockInPreOrder.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=purchase.StockInPreOrder.search) | `Purchase.StockInPreOrderSearch` | 预约入库单查询 | page | - | - | - | - | - |

## sales

| 官网 | 方法 | 用途 | 调用 | PHP | Python | C# | Java | 旧版 PHP |
|---|---|---|---|---|---|---|---|---|
| [sales.LogisticsSync.update](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.LogisticsSync.update) | `Sales.LogisticsSyncUpdate` | 物流同步状态回传 | call | call | call | call | call | - |
| [sales.RawTrade.pushSelf](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.RawTrade.pushSelf) | `Sales.RawTradePushSelf` | 原始单推送 | call | call | call | call | call | - |
| [sales.TradeQuery.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.TradeQuery.queryWithDetail) | `Sales.TradeQueryQueryWithDetail` | 订单查询 | page | page | page | page | page | page |
| [sales.LogisticsSync.getSyncListExt](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.LogisticsSync.getSyncListExt) | `Sales.LogisticsSyncGetSyncListExt` | 待同步列表查询 | page | page | page | page | page | page |
| [sales.StockSync.cancelSync](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.StockSync.cancelSync) | `Sales.StockSyncCancelSync` | 取消当前同步 | call | call | call | call | call | call |
| [sales.StockSync.syncFail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.StockSync.syncFail) | `Sales.StockSyncSyncFail` | 库存同步失败 | call | call | call | call | call | call |
| [sales.StockSync.syncSuccess](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.StockSync.syncSuccess) | `Sales.StockSyncSyncSuccess` | 库存同步成功 | call | call | call | call | call | call |
| [sales.StockSync.getSelfWaitSyncIdListOpen](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.StockSync.getSelfWaitSyncIdListOpen) | `Sales.StockSyncGetSelfWaitSyncIdListOpen` | 获取自有平台货品需要同步信息 | call | call | call | call | call | call |
| [sales.TradeQuery.queryHistoryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.TradeQuery.queryHistoryWithDetail) | `Sales.TradeQueryQueryHistoryWithDetail` | 历史订单查询 | page | page | page | page | page | page |
| [sales.RawTrade.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.RawTrade.search) | `Sales.RawTradeSearch` | 原始单查询 | page | page | page | page | page | - |
| [sales.TradeQuery.getTradeMergedLog](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.TradeQuery.getTradeMergedLog) | `Sales.TradeQueryGetTradeMergedLog` | 被合并订单查询 | page | page | page | page | page | - |
| [sales.StockSync.calcStock](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.StockSync.calcStock) | `Sales.StockSyncCalcStock` | 库存同步计算查询 | call | call | call | call | call | - |
| [sales.TradeEdit.modifyRemark](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.TradeEdit.modifyRemark) | `Sales.TradeEditModifyRemark` | 订单客服备注修改 | call | call | call | call | call | - |
| [sales.RawTrade.searchHistory](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.RawTrade.searchHistory) | `Sales.RawTradeSearchHistory` | 历史原始单查询 | page | page | page | page | page | - |
| [sales.jit.JitRefund.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.jit.JitRefund.search) | `Sales.JitJitRefundSearch` | JIT退货单查询 | page | page | page | page | page | - |
| [sales.RawTrade.pushSelf2](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.RawTrade.pushSelf2) | `Sales.RawTradePushSelf2` | 原始单推送2 | call | call | call | call | call | - |
| [sales.Payment.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.Payment.queryWithDetail) | `Sales.PaymentQueryWithDetail` | 销售收付单查询 | page | page | page | page | page | - |
| [sales.TradeImport.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.TradeImport.upload) | `Sales.TradeImportUpload` | 已完成订单推送 | call | call | call | call | call | - |
| [sales.TradeQuery.getLog](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.TradeQuery.getLog) | `Sales.TradeQueryGetLog` | 订单日志查询 | call | - | - | - | - | - |
| [sales.TradeEdit.toException](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.TradeEdit.toException) | `Sales.TradeEditToException` | 订单转异常订单 | call | call | call | call | call | - |
| [sales.StockSync.batchCalcStock](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.StockSync.batchCalcStock) | `Sales.StockSyncBatchCalcStock` | 库存同步计算查询（批量） | call | call | call | call | call | - |
| [sales.TradeQuery.querySelfOrderWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.TradeQuery.querySelfOrderWithDetail) | `Sales.TradeQueryQuerySelfOrderWithDetail` | 订单查询（仅返回自有平台、线下平台订单信息） | page | page | page | page | page | - |
| [sales.RawTrade.searchHistorySelfOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.RawTrade.searchHistorySelfOrder) | `Sales.RawTradeSearchHistorySelfOrder` | 历史原始单查询（仅返回自有平台、线下平台订单） | page | page | page | page | page | - |
| [sales.TradeQuery.queryHistorySelfOrderWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.TradeQuery.queryHistorySelfOrderWithDetail) | `Sales.TradeQueryQueryHistorySelfOrderWithDetail` | 历史订单查询（仅返回自有平台、线下平台订单） | page | page | page | page | page | - |
| [sales.RawTrade.searchSelfOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.RawTrade.searchSelfOrder) | `Sales.RawTradeSearchSelfOrder` | 原始单查询（仅返回自有平台、线下平台订单） | page | page | page | page | page | - |
| [sales.TradeQuery.getLog2](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.TradeQuery.getLog2) | `Sales.TradeQueryGetLog2` | 订单日志批量查询 | call | - | - | - | - | - |
| [sales.TradeEdit.uploadChangeGoodsByApi](https://open.wangdian.cn/qjb/open/apidoc/doc?path=sales.TradeEdit.uploadChangeGoodsByApi) | `Sales.TradeEditUploadChangeGoodsByApi` | 优先级换货策略写入和更新 | call | call | call | call | call | - |

## setting

| 官网 | 方法 | 用途 | 调用 | PHP | Python | C# | Java | 旧版 PHP |
|---|---|---|---|---|---|---|---|---|
| [setting.CustomAttr.getTradeLabel](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.CustomAttr.getTradeLabel) | `Setting.CustomAttrGetTradeLabel` | 订单标签查询 | page | - | - | - | - | - |
| [setting.Logistics.queryLogistics](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.Logistics.queryLogistics) | `Setting.LogisticsQueryLogistics` | 物流公司查询 | page | page | page | page | page | - |
| [setting.PurchaseProvider.queryDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.PurchaseProvider.queryDetail) | `Setting.PurchaseProviderQueryDetail` | 供应商查询 | page | page | page | page | page | page |
| [setting.Warehouse.queryWarehouse](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.Warehouse.queryWarehouse) | `Setting.WarehouseQueryWarehouse` | 仓库查询 | page | page | page | page | page | page |
| [setting.Shop.queryShop](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.Shop.queryShop) | `Setting.ShopQueryShop` | 店铺查询 | page | page | page | page | page | page |
| [setting.PurchaseProvider.push](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.PurchaseProvider.push) | `Setting.PurchaseProviderPush` | 供应商信息推送 | call | call | call | call | call | call |
| [setting.Shop.updateShop](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.Shop.updateShop) | `Setting.ShopUpdateShop` | 店铺更新 | call | call | call | call | call | call |
| [setting.Employee.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.Employee.search) | `Setting.EmployeeSearch` | 员工查询 | page | page | page | page | page | - |
| [setting.strategy.VirtualWarehouse.warehouseSearch](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.strategy.VirtualWarehouse.warehouseSearch) | `Setting.StrategyVirtualWarehouseWarehouseSearch` | 虚拟仓仓库查询 | page | page | page | page | page | - |
| [setting.OperationReason.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.OperationReason.search) | `Setting.OperationReasonSearch` | 退换原因查询 | page | - | - | - | page | - |
| [setting.Address.provinceSearch](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.Address.provinceSearch) | `Setting.AddressProvinceSearch` | 地址查询-省 | page | - | - | - | page | - |
| [setting.Address.citySearch](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.Address.citySearch) | `Setting.AddressCitySearch` | 地址查询-市 | page | - | - | - | page | - |
| [setting.Address.districtSearch](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.Address.districtSearch) | `Setting.AddressDistrictSearch` | 地址查询-区 | page | - | - | - | page | - |
| [setting.strategy.VirtualWarehouse.query](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.strategy.VirtualWarehouse.query) | `Setting.StrategyVirtualWarehouseQuery` | 虚拟仓信息查询 | page | - | - | - | page | - |
| [setting.MeasureUnit.searchUnitAll](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.MeasureUnit.searchUnitAll) | `Setting.MeasureUnitSearchUnitAll` | 辅助单位查询 | page | page | page | page | page | - |
| [setting.strategy.VirtualWarehouse.stockSearch](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.strategy.VirtualWarehouse.stockSearch) | `Setting.StrategyVirtualWarehouseStockSearch` | 虚拟仓库存查询 | page | page | page | page | page | - |
| [setting.strategy.VirtualWarehouse.create](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.strategy.VirtualWarehouse.create) | `Setting.StrategyVirtualWarehouseCreate` | 虚拟仓单据创建 | call | call | call | call | call | - |
| [setting.strategy.VirtualWarehouse.orderSearch](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.strategy.VirtualWarehouse.orderSearch) | `Setting.StrategyVirtualWarehouseOrderSearch` | 虚拟仓单据查询 | page | page | page | page | page | - |
| [setting.strategy.VirtualWarehouse.strategyAllocationCreate](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.strategy.VirtualWarehouse.strategyAllocationCreate) | `Setting.StrategyVirtualWarehouseStrategyAllocationCreate` | 虚拟仓库存分配策略创建 | call | call | call | call | call | - |
| [setting.strategy.VirtualWarehouse.reserveExtractAdd](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.strategy.VirtualWarehouse.reserveExtractAdd) | `Setting.StrategyVirtualWarehouseReserveExtractAdd` | 虚拟仓库存释放策略新建 | call | call | call | call | call | - |
| [setting.strategy.VirtualWarehouse.strategyAllocationQuery](https://open.wangdian.cn/qjb/open/apidoc/doc?path=setting.strategy.VirtualWarehouse.strategyAllocationQuery) | `Setting.StrategyVirtualWarehouseStrategyAllocationQuery` | 虚拟仓库存分配策略查询 | page | page | page | page | page | - |

## statistic

| 官网 | 方法 | 用途 | 调用 | PHP | Python | C# | Java | 旧版 PHP |
|---|---|---|---|---|---|---|---|---|
| [statistic.StockoutCollect.queryCostWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=statistic.StockoutCollect.queryCostWithDetail) | `Statistic.StockoutCollectQueryCostWithDetail` | 出库瞬时成本查询 | page | page | page | page | page | - |
| [statistic.StockinCollect.queryCostWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=statistic.StockinCollect.queryCostWithDetail) | `Statistic.StockinCollectQueryCostWithDetail` | 入库瞬时成本查询 | page | page | page | page | page | - |

## wms

| 官网 | 方法 | 用途 | 调用 | PHP | Python | C# | Java | 旧版 PHP |
|---|---|---|---|---|---|---|---|---|
| [wms.stockout.Sales.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Sales.queryWithDetail) | `WMS.StockoutSalesQueryWithDetail` | 销售出库单查询 | page | page | page | page | page | page |
| [wms.stockout.Sales.weighingExt](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Sales.weighingExt) | `WMS.StockoutSalesWeighingExt` | 重量回传 | call | call | call | call | call | - |
| [wms.stockout.Sales.onceWeighing](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Sales.onceWeighing) | `WMS.StockoutSalesOnceWeighing` | 重量回传2 | call | call | call | call | call | - |
| [wms.stockout.Sales.queryHistoryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Sales.queryHistoryWithDetail) | `WMS.StockoutSalesQueryHistoryWithDetail` | 历史销售出库单查询 | page | page | page | page | page | page |
| [wms.stockout.Sales.onceWeighingByNo](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Sales.onceWeighingByNo) | `WMS.StockoutSalesOnceWeighingByNo` | 重量回传3 | call | call | call | call | call | - |
| [wms.stockout.Sales.salesWeighing](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Sales.salesWeighing) | `WMS.StockoutSalesSalesWeighing` | 重量回传4 | call | call | call | call | call | - |
| [wms.stockout.Sales.searchLogistics](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Sales.searchLogistics) | `WMS.StockoutSalesSearchLogistics` | 物流单查询 | page | page | page | page | page | - |
| [wms.stockout.Sales.searchPositionDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Sales.searchPositionDetail) | `WMS.StockoutSalesSearchPositionDetail` | 销售出库实际出库明细查询 | page | page | page | page | page | - |
| [wms.stockout.Sales.searchCancel](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Sales.searchCancel) | `WMS.StockoutSalesSearchCancel` | 已取消出库单查询 | page | page | page | page | page | - |
| [wms.stockin.Purchase.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Purchase.upload) | `WMS.StockinPurchaseUpload` | 采购入库单推送 | call | call | call | call | call | - |
| [wms.stockin.Purchase.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Purchase.queryWithDetail) | `WMS.StockinPurchaseQueryWithDetail` | 采购入库单查询 | page | page | page | page | page | - |
| [wms.stockout.PurchaseReturn.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.PurchaseReturn.queryWithDetail) | `WMS.StockoutPurchaseReturnQueryWithDetail` | 采购退货出库单查询 | page | page | page | page | page | - |
| [wms.stockin.Purchase.cancel](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Purchase.cancel) | `WMS.StockinPurchaseCancel` | 采购入库单取消 | call | call | call | call | call | call |
| [wms.stockout.PurchaseReturn.createOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.PurchaseReturn.createOrder) | `WMS.StockoutPurchaseReturnCreateOrder` | 采购退货出库单创建 | call | call | call | call | call | - |
| [wms.stockin.Purchase.quickCreateByApi](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Purchase.quickCreateByApi) | `WMS.StockinPurchaseQuickCreateByApi` | 快速采购入库单创建 | call | call | call | call | call | - |
| [wms.MoveOrder.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.MoveOrder.queryWithDetail) | `WMS.MoveOrderQueryWithDetail` | 移位单查询 | page | page | page | page | page | - |
| [wms.StockSpec.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.StockSpec.search) | `WMS.StockSpecSearch` | 库存查询 | page | page | page | page | page | page |
| [wms.StockPd.stockSyncByPd](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.StockPd.stockSyncByPd) | `WMS.StockPdStockSyncByPd` | 创建盘点单 | call | call | call | call | call | - |
| [wms.stockin.Other.createOtherOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Other.createOtherOrder) | `WMS.StockinOtherCreateOtherOrder` | 其它入库单新建 | call | call | call | call | call | call |
| [wms.stocktransfer.Manage.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stocktransfer.Manage.queryWithDetail) | `WMS.StocktransferManageQueryWithDetail` | 调拨单查询 | page | page | page | page | page | - |
| [wms.stockout.OtherQuery.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.OtherQuery.queryWithDetail) | `WMS.StockoutOtherQueryQueryWithDetail` | 其它出库单查询 | page | page | page | page | page | - |
| [wms.stockin.Other.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Other.queryWithDetail) | `WMS.StockinOtherQueryWithDetail` | 其它入库单查询 | page | page | page | page | page | page |
| [wms.stockin.Transfer.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Transfer.queryWithDetail) | `WMS.StockinTransferQueryWithDetail` | 调拨入库单查询 | page | page | page | page | page | page |
| [wms.StockSpec.queryAvailableStock](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.StockSpec.queryAvailableStock) | `WMS.StockSpecQueryAvailableStock` | 可用库存查询 | page | page | page | page | page | page |
| [wms.stockout.Other.createOther](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Other.createOther) | `WMS.StockoutOtherCreateOther` | 其它出库单新建 | call | call | call | call | call | call |
| [wms.stockout.Transfer.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Transfer.queryWithDetail) | `WMS.StockoutTransferQueryWithDetail` | 调拨出库单查询 | page | page | page | page | page | page |
| [wms.stockin.Transfer.cancelOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Transfer.cancelOrder) | `WMS.StockinTransferCancelOrder` | 调拨单入库取消 | call | call | call | call | call | call |
| [wms.StockPd.queryStockPdInDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.StockPd.queryStockPdInDetail) | `WMS.StockPdQueryStockPdInDetail` | 盘点入库单查询 | page | page | page | page | page | page |
| [wms.StockPd.queryStockPdOutDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.StockPd.queryStockPdOutDetail) | `WMS.StockPdQueryStockPdOutDetail` | 盘点出库单查询 | page | page | page | page | page | page |
| [wms.stockout.Transfer.cancelOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Transfer.cancelOrder) | `WMS.StockoutTransferCancelOrder` | 调拨单出库取消 | call | call | call | call | call | call |
| [wms.stocktransfer.Manage.cancelOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stocktransfer.Manage.cancelOrder) | `WMS.StocktransferManageCancelOrder` | 调拨单取消 | call | call | call | call | call | call |
| [wms.stockin.Transfer.createOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Transfer.createOrder) | `WMS.StockinTransferCreateOrder` | 调拨入库单新建 | call | call | call | call | call | call |
| [wms.stockout.Transfer.createOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Transfer.createOrder) | `WMS.StockoutTransferCreateOrder` | 调拨出库单新建 | call | call | call | call | call | call |
| [wms.stocktransfer.Edit.createOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stocktransfer.Edit.createOrder) | `WMS.StocktransferEditCreateOrder` | 调拨单新建 | call | call | call | call | call | call |
| [wms.StockShelve.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.StockShelve.queryWithDetail) | `WMS.StockShelveQueryWithDetail` | 补货单查询 | page | page | page | page | page | page |
| [wms.StockSpec.queryChangeHistory](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.StockSpec.queryChangeHistory) | `WMS.StockSpecQueryChangeHistory` | 库存变化查询 | page | page | page | page | page | page |
| [wms.stocktransfer.Manage.pending](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stocktransfer.Manage.pending) | `WMS.StocktransferManagePending` | 调拨单停止等待 | call | call | call | call | call | call |
| [wms.stockother.Out.push](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockother.Out.push) | `WMS.StockotherOutPush` | 其它出库业务单创建 | call | call | call | call | - | call |
| [wms.stockother.In.push](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockother.In.push) | `WMS.StockotherInPush` | 其它入库业务单创建 | call | call | call | call | call | call |
| [wms.stockout.Process.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Process.queryWithDetail) | `WMS.StockoutProcessQueryWithDetail` | 生产出库查询 | page | page | page | page | page | page |
| [wms.stockin.Process.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Process.queryWithDetail) | `WMS.StockinProcessQueryWithDetail` | 生产入库查询 | page | page | page | page | page | page |
| [wms.outer.OuterOut.createOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.outer.OuterOut.createOrder) | `WMS.OuterOuterOutCreateOrder` | 外仓调整出库单创建 | call | call | call | call | - | call |
| [wms.outer.OuterIn.createOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.outer.OuterIn.createOrder) | `WMS.OuterOuterInCreateOrder` | 外仓调整入库单创建 | call | call | call | call | call | call |
| [wms.outer.OuterOut.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.outer.OuterOut.queryWithDetail) | `WMS.OuterOuterOutQueryWithDetail` | 外仓调整出库单查询 | page | page | page | page | - | page |
| [wms.outer.OuterIn.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.outer.OuterIn.queryWithDetail) | `WMS.OuterOuterInQueryWithDetail` | 外仓调整入库单查询 | page | page | page | page | page | page |
| [wms.stockdefect.DefectChange.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockdefect.DefectChange.search) | `WMS.StockdefectDefectChangeSearch` | 正残转换单查询 | page | page | page | page | page | - |
| [wms.stockother.OutQuery.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockother.OutQuery.queryWithDetail) | `WMS.StockotherOutQueryQueryWithDetail` | 其它出库业务单查询 | page | page | page | page | - | - |
| [wms.stockother.InQuery.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockother.InQuery.queryWithDetail) | `WMS.StockotherInQueryQueryWithDetail` | 其它入库业务单查询 | page | page | page | page | page | - |
| [wms.stockout.SalesPick.pickListOverviewForApi](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.SalesPick.pickListOverviewForApi) | `WMS.StockoutSalesPickPickListOverviewForApi` | 分拣单全览 | call | call | call | call | call | - |
| [wms.PositionCapacity.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.PositionCapacity.search) | `WMS.PositionCapacitySearch` | 默认货位查询 | page | page | page | page | page | - |
| [wms.stockout.Pack.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Pack.search) | `WMS.StockoutPackSearch` | 装箱单查询 | page | page | page | page | page | - |
| [wms.stockin.JitRefund.searchOrderWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.JitRefund.searchOrderWithDetail) | `WMS.StockinJitRefundSearchOrderWithDetail` | JIT退货入库单查询 | page | page | page | page | page | - |
| [wms.stockout.JitOrder.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.JitOrder.search) | `WMS.StockoutJitOrderSearch` | JIT出库单查询 | page | page | page | page | page | - |
| [wms.GoodsSN.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.GoodsSN.queryWithDetail) | `WMS.GoodsSNQueryWithDetail` | SN码查询 | page | page | page | page | page | - |
| [wms.StockSpec.search2](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.StockSpec.search2) | `WMS.StockSpecSearch2` | 库存查询2 | page | page | page | page | page | - |
| [wms.StockPd.queryStockPd](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.StockPd.queryStockPd) | `WMS.StockPdQueryStockPd` | 盘点单查询 | page | page | page | page | page | - |
| [wms.StockPd.queryStockPdDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.StockPd.queryStockPdDetail) | `WMS.StockPdQueryStockPdDetail` | 盘点单明细查询 | page | page | page | page | page | - |
| [wms.stockin.Base.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Base.search) | `WMS.StockinBaseSearch` | 入库单查询 | page | page | page | page | page | - |
| [wms.stockout.Base.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Base.search) | `WMS.StockoutBaseSearch` | 出库单查询 | page | page | page | page | page | - |
| [wms.StockSpec.stockDetailSearch](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.StockSpec.stockDetailSearch) | `WMS.StockSpecStockDetailSearch` | 库存明细查询 | call | call | call | call | call | - |
| [wms.stockout.Base.searchSN](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Base.searchSN) | `WMS.StockoutBaseSearchSN` | 出库SN查询 | page | - | - | - | - | - |
| [wms.stockin.Base.searchSN](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Base.searchSN) | `WMS.StockinBaseSearchSN` | 入库SN查询 | page | - | - | - | - | - |
| [wms.stockin.Base.uploadSN](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Base.uploadSN) | `WMS.StockinBaseUploadSN` | 入库SN明细推送 | call | call | call | call | call | - |
| [wms.stockout.Base.uploadSN](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Base.uploadSN) | `WMS.StockoutBaseUploadSN` | 出库SN明细推送 | call | call | call | call | call | - |
| [wms.stockin.Other.cancelOtherOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Other.cancelOtherOrder) | `WMS.StockinOtherCancelOtherOrder` | 其它入库单取消 | call | call | call | call | call | - |
| [wms.stockout.Other.cancelOtherOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockout.Other.cancelOtherOrder) | `WMS.StockoutOtherCancelOtherOrder` | 其它出库单取消 | call | call | call | call | call | - |
| [wms.GoodsPack.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.GoodsPack.upload) | `WMS.GoodsPackUpload` | 箱码新建 | call | call | call | call | call | - |
| [wms.stockother.In.cancelOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockother.In.cancelOrder) | `WMS.StockotherInCancelOrder` | 其它入库业务单据取消 | call | call | call | call | call | - |
| [wms.stockother.Out.cancelOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockother.Out.cancelOrder) | `WMS.StockotherOutCancelOrder` | 其它出库业务单据取消 | call | call | call | call | - | - |
| [wms.outer.OuterTransfer.createByApi](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.outer.OuterTransfer.createByApi) | `WMS.OuterOuterTransferCreateByApi` | 外仓快速调拨 | call | call | call | call | call | - |
| [wms.GoodsBatch.createByApi](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.GoodsBatch.createByApi) | `WMS.GoodsBatchCreateByApi` | 批次号创建 | call | call | call | call | call | - |
| [wms.ErrorCorrection.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.ErrorCorrection.queryWithDetail) | `WMS.ErrorCorrectionQueryWithDetail` | 纠错单查询 | page | page | page | page | page | - |
| [wms.stockin.Process.createOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Process.createOrder) | `WMS.StockinProcessCreateOrder` | 生产入库单创建 | call | call | call | call | call | - |
| [wms.stockin.Refund.queryWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Refund.queryWithDetail) | `WMS.StockinRefundQueryWithDetail` | 退货入库单查询 | page | page | page | page | page | page |
| [wms.stockin.PreStockin.createExt](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.PreStockin.createExt) | `WMS.StockinPreStockinCreateExt` | 创建退货预入库 | call | call | call | call | call | call |
| [wms.stockin.PreStockin.search](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.PreStockin.search) | `WMS.StockinPreStockinSearch` | 预入库单据查询 | page | page | page | page | page | page |
| [wms.stockin.PreStockin.cancel](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.PreStockin.cancel) | `WMS.StockinPreStockinCancel` | 退货预入库单取消 | call | call | call | call | call | call |
| [wms.stockin.Refund.createOrder](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Refund.createOrder) | `WMS.StockinRefundCreateOrder` | 退货入库单推送 | call | call | call | call | call | - |
| [wms.stockin.SmartRefund.upload](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.SmartRefund.upload) | `WMS.StockinSmartRefundUpload` | 快速退货 | call | call | call | call | call | - |
| [wms.stockin.Refund.queryHisWithDetail](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Refund.queryHisWithDetail) | `WMS.StockinRefundQueryHisWithDetail` | 历史退货入库单查询 | page | page | page | page | page | - |
| [wms.stockin.Refund.returnLogisticsPackageQuery](https://open.wangdian.cn/qjb/open/apidoc/doc?path=wms.stockin.Refund.returnLogisticsPackageQuery) | `WMS.StockinRefundReturnLogisticsPackageQuery` | 退货物流包裹查询 | page | - | - | - | - | - |

## 其他 SDK 方法

以下 424 个方法仅在本地 SDK 中找到，使用 `Call` 或 `PageCall` 时请按实际授权和参数约定传值。

| 接口 | PHP | Python | C# | Java | 旧版 PHP |
|---|---|---|---|---|---|
| `aftersales.refund.RawRefund.blockForRefund` | call | call | call | call | - |
| `aftersales.refund.RawRefund.push` | call | call | call | call | - |
| `aftersales.refund.RawRefund.pushTmgj` | call | call | call | call | - |
| `aftersales.refund.RawRefund.upload3` | call | call | call | call | - |
| `aftersales.refund.RawRefund.upload4` | call | call | call | call | - |
| `aftersales.refund.Refund.batchCheckRefund` | call | call | call | call | - |
| `aftersales.refund.Refund.batchTradeCancelOrRefund` | call | call | call | call | - |
| `aftersales.refund.Refund.confirmSalesReturn` | call | call | call | call | - |
| `aftersales.refund.Refund.createOrder` | call | call | call | call | - |
| `aftersales.refund.Refund.modifyRefundRemarkByApi` | call | call | call | call | - |
| `aftersales.refund.Refund.queryRefundByPdd` | page | page | page | page | - |
| `aftersales.refund.Refund.queryRefundStockout` | page | page | page | page | - |
| `aftersales.refund.Refund.refundBatchCancel` | call | call | call | call | - |
| `aftersales.refund.Refund.searchRefundNo` | call | call | call | call | - |
| `aftersales.refund.Refund.searchRefundOrder` | page | page | page | page | - |
| `aftersales.refund.Refund.sfReverseRevStatusPush` | call | call | call | call | - |
| `aftersales.refund.Refund.sfReverseSchStatusPush` | call | call | call | call | - |
| `aftersales.refund.Refund.stopWaitByApi` | call | call | call | call | - |
| `alibaba.AlibabaDaiFa.confirmSalesOut` | call | call | call | call | - |
| `composite.Composite.cancelOrderByApi` | call | call | call | call | - |
| `crm.Customer.batchUpdateCustomer` | call | call | call | call | - |
| `crm.Customer.batchUpdateCustomerClass` | call | call | call | call | - |
| `crm.Customer.createOrUpdateCrmAttr` | call | call | call | call | - |
| `crm.Customer.createOrUpdateCrmClass` | call | call | call | call | - |
| `crm.Customer.search` | page | page | page | page | - |
| `crm.Customer.upload` | call | call | call | call | - |
| `crm.cardnotice.MsgCardNoticeRecord.updateCardNoticeStatus` | call | call | call | call | - |
| `data.DataMonitor.killTaskThread` | call | call | call | call | - |
| `data.DataMonitor.query` | call | call | call | call | - |
| `data.DataMonitor.queryDetailWaitNum` | call | call | call | call | - |
| `data.DataMonitor.queryOneProcessingSpeed` | call | call | call | call | - |
| `data.DataMonitor.queryOneWaitNum` | call | call | call | call | - |
| `data.DataMonitor.queryTaskThread` | call | call | call | call | - |
| `data.DataMonitor.queryWaitNum` | call | call | call | call | - |
| `fenxiao.account.Account.gxGetMarketingClassApi` | call | call | call | call | - |
| `fenxiao.account.FenxiaoRelation.search` | page | page | page | page | - |
| `fenxiao.finance.AccountRecharge.createGxRechargeOrder` | call | call | call | call | - |
| `fenxiao.finance.AccountRecharge.fxZfbWalletRecharge` | call | call | call | call | - |
| `fenxiao.finance.AccountRecharge.queryWithDetail` | page | page | page | page | - |
| `fenxiao.finance.AccountRecharge.searchFxAccount` | call | call | call | call | - |
| `fenxiao.goods.InProviderGoods.relationGoods` | call | call | call | call | - |
| `fenxiao.goods.InProviderGoods.search` | call | call | call | call | - |
| `fenxiao.goods.InProviderGoods.unRelationGoods` | call | call | call | call | - |
| `fenxiao.goods.InProviderGoods.updateFxGoodsPrice` | call | call | call | call | - |
| `fenxiao.goods.InProviderGoods.uploadSpecialPriceRule` | call | call | call | call | - |
| `fenxiao.statistic.FenxiaoSalesStatistic.gxStatSpecDaysellQueryApi` | page | page | page | page | - |
| `finance.RawPayment.pushNewRawPaymentDetail` | call | call | call | call | - |
| `finance.RawPayment.pushPaymentItem` | call | call | call | call | - |
| `finance.RawPayment.pushRawJingDongDetail` | call | call | call | call | - |
| `finance.RawPayment.pushRawPaymentDetail` | call | call | call | call | - |
| `finance.StockCost.upload` | call | call | call | call | - |
| `finance.invoice.InvoiceOrder.push` | call | call | call | call | - |
| `finance.invoice.InvoiceOrder.pushAmount` | call | call | call | call | - |
| `finance.invoice.InvoiceOrder.querySubsidyOrder` | page | page | page | page | - |
| `finance.invoice.InvoiceOrder.syncInvoiceChange` | call | call | call | call | - |
| `goods.ApiGoods.batchDownloadGoodsForPdk` | call | call | call | call | - |
| `goods.ApiGoods.getForFenxiao` | call | call | call | call | - |
| `goods.ApiGoods.push` | call | call | call | call | - |
| `goods.ApiGoods.refreshAutoMatch` | call | call | call | call | - |
| `goods.ApiGoods.uploadApiSpecNo` | call | call | call | call | - |
| `goods.Barcode.deleteByMerchantNoAndBarcode` | call | call | call | call | - |
| `goods.Goods.pushAndSyncFenxiao` | call | call | call | call | - |
| `goods.Goods.pushGoods` | call | call | call | call | - |
| `goods.Goods.pushKeepSpecNo` | call | call | call | call | - |
| `goods.Goods.queryGoodsForPdk` | call | call | call | call | - |
| `goods.GoodsBrand.queryBrand` | call | call | call | call | - |
| `goods.GoodsClass.queryClasses` | call | call | call | call | - |
| `goods.GoodsDrp.push` | call | call | call | call | - |
| `goods.GoodsSpec.get` | call | call | call | call | - |
| `goods.GoodsSpec.getIdList` | call | call | call | call | - |
| `goods.GoodsSpec.query` | page | page | page | page | - |
| `goods.GoodsSpec.queryNotGxCount` | call | call | call | call | - |
| `goods.GoodsSpec.querySpecGx` | page | page | page | page | - |
| `goods.Suite.getForFenxiao` | call | call | call | call | - |
| `goods.Suite.upload` | call | call | call | call | - |
| `goods.goodsExchange.GoodsSpecSuiteExchange.search` | page | page | page | page | - |
| `oa.KftMessage.markRead` | call | call | call | call | - |
| `oa.KftMessage.mine` | call | call | call | call | - |
| `oa.QianniuTask.accept` | call | call | call | call | - |
| `oa.QianniuTask.append` | call | call | call | call | - |
| `oa.QianniuTask.cancel` | call | call | call | call | - |
| `oa.QianniuTask.check` | call | call | call | call | - |
| `oa.QianniuTask.createOrUpdate` | call | call | call | call | - |
| `oa.QianniuTask.crmQuery` | call | call | call | call | - |
| `oa.QianniuTask.getClass` | call | call | call | call | - |
| `oa.QianniuTask.getInfoByModel` | call | call | call | call | - |
| `oa.QianniuTask.getLogs` | call | call | call | call | - |
| `oa.QianniuTask.getModel` | call | call | call | call | - |
| `oa.QianniuTask.providerQuery` | call | call | call | call | - |
| `oa.QianniuTask.query` | call | call | call | call | - |
| `oa.QianniuTask.revert` | call | call | call | call | - |
| `oa.QianniuTask.submit` | call | call | call | call | - |
| `oa.QianniuTask.workLinkCreate` | call | call | call | call | - |
| `oa.Task.createByApi` | call | call | call | call | - |
| `oa.Task.queryByApi` | page | page | page | page | - |
| `process.Process.cancelByApi` | call | call | call | call | - |
| `purchase.ProviderGoods.providerGoods7DaysSalesNumQuery` | call | call | call | call | - |
| `purchase.ProviderGoods.query` | page | page | page | page | - |
| `purchase.PurchaseAlarm.query` | page | page | page | page | - |
| `purchase.PurchaseAlarm.queryByGoods` | page | page | page | page | - |
| `purchase.PurchaseAlarm.queryByProvider` | page | page | page | page | - |
| `purchase.PurchaseAlarm.queryBySpec` | page | page | page | page | - |
| `purchase.PurchaseAlarm.queryForWarehouse` | page | page | page | page | - |
| `purchase.PurchaseOrder.cancle1688Order` | call | call | call | call | - |
| `purchase.PurchaseOrder.confirmPurchaseIn` | call | call | call | call | - |
| `purchase.PurchaseOrder.createOrderExt` | call | call | call | call | - |
| `purchase.PurchaseOrder.handleUncheck` | call | call | call | call | - |
| `purchase.PurchaseOrder.payment1688Order` | call | call | call | call | - |
| `purchase.PurchaseOrder.query` | page | page | page | page | - |
| `purchase.PurchaseOrder.queryOrderDetail` | page | page | page | page | - |
| `purchase.PurchaseOrder.queryOrderDetailForTab` | page | page | page | page | - |
| `purchase.PurchaseOrder.updateOrder` | call | call | call | call | - |
| `purchase.PurchaseOrder.updatePurchaseDetailAmount` | call | call | call | call | - |
| `purchase.PurchaseReturn.confirmPurchaseReturn` | call | call | call | call | - |
| `purchase.PurchaseReturn.createOrderExt` | call | call | call | call | - |
| `purchase.PurchaseReturn.queryWithDetailZX` | page | page | page | page | - |
| `purchase.PurchaseReturn.wmsRecheck` | call | call | call | call | - |
| `purchase.StockInPreOrder.uncheckForApi` | call | call | call | call | - |
| `purchase.StockInPreOrder.updateForExternalSystem` | call | call | call | call | - |
| `purchase.StockInPreOrder.upload` | call | call | call | call | - |
| `sales.AftersaleSupplement.push` | call | call | call | call | - |
| `sales.HisTradeQuery.unFile` | call | call | call | call | - |
| `sales.LogisticsSync.getSpecialOids` | call | call | call | call | - |
| `sales.LogisticsSync.getSyncList` | call | call | call | call | - |
| `sales.LogisticsSync.getWaitSyncList` | call | call | call | call | - |
| `sales.LogisticsSync.logisticsSyncList` | call | call | call | call | - |
| `sales.LogisticsSync.queryIMEI` | call | call | call | call | - |
| `sales.LogisticsSync.querySN` | call | call | call | call | - |
| `sales.LogisticsSync.salesLogisticsSync` | call | call | call | call | - |
| `sales.LogisticsSync.search` | page | page | page | page | - |
| `sales.Qianniu.addGifts` | call | call | call | call | - |
| `sales.Qianniu.authLogin` | call | call | call | call | - |
| `sales.Qianniu.authLogoff` | call | call | call | call | - |
| `sales.Qianniu.authQueryEmployee` | call | call | call | call | - |
| `sales.Qianniu.bindEmployeeId` | call | call | call | call | - |
| `sales.Qianniu.blockStockout` | call | call | call | call | - |
| `sales.Qianniu.cfgGetCustomProp` | call | call | call | call | - |
| `sales.Qianniu.cfgGetFlags` | call | call | call | call | - |
| `sales.Qianniu.cfgGetWarehouse` | call | call | call | call | - |
| `sales.Qianniu.changeFlag` | call | call | call | call | - |
| `sales.Qianniu.changeLogistics` | call | call | call | call | - |
| `sales.Qianniu.changeWarehouse` | call | call | call | call | - |
| `sales.Qianniu.checkinTrade` | call | call | call | call | - |
| `sales.Qianniu.checkoutTrade` | call | call | call | call | - |
| `sales.Qianniu.freezeTrade` | call | call | call | call | - |
| `sales.Qianniu.getAddressDict` | call | call | call | call | - |
| `sales.Qianniu.getErpInfo` | call | call | call | call | - |
| `sales.Qianniu.getHeader` | call | call | call | call | - |
| `sales.Qianniu.getLogistics` | call | call | call | call | - |
| `sales.Qianniu.getReasonsByType` | call | call | call | call | - |
| `sales.Qianniu.getRefundOrders` | call | call | call | call | - |
| `sales.Qianniu.getTradeFlags` | call | call | call | call | - |
| `sales.Qianniu.getTradeLogs` | call | call | call | call | - |
| `sales.Qianniu.getTradeSpecs` | call | call | call | call | - |
| `sales.Qianniu.hrQueryEmployee` | call | call | call | call | - |
| `sales.Qianniu.maintainReasons` | call | call | call | call | - |
| `sales.Qianniu.parseAddress` | call | call | call | call | - |
| `sales.Qianniu.queryLogisticsTrace` | call | call | call | call | - |
| `sales.Qianniu.queryRefund` | call | call | call | call | - |
| `sales.Qianniu.queryRelatedSpecs` | call | call | call | call | - |
| `sales.Qianniu.queryStock` | call | call | call | call | - |
| `sales.Qianniu.queryTrade` | call | call | call | call | - |
| `sales.Qianniu.refundCancel` | call | call | call | call | - |
| `sales.Qianniu.refundCheck` | call | call | call | call | - |
| `sales.Qianniu.refundCreate` | call | call | call | call | - |
| `sales.Qianniu.refundGet` | call | call | call | call | - |
| `sales.Qianniu.refundGetSalesOrders` | call | call | call | call | - |
| `sales.Qianniu.refundGetSetting` | call | call | call | call | - |
| `sales.Qianniu.refundUpdate` | call | call | call | call | - |
| `sales.Qianniu.revertCheck` | call | call | call | call | - |
| `sales.Qianniu.tradeCancel` | call | call | call | call | - |
| `sales.Qianniu.tradeCheck` | call | call | call | call | - |
| `sales.Qianniu.tradeCreateReissue` | call | call | call | call | - |
| `sales.Qianniu.tradeExamineTrade` | call | call | call | call | - |
| `sales.Qianniu.tradeReplaceGoods` | call | call | call | call | - |
| `sales.Qianniu.unFuzzyInfo` | call | call | call | call | - |
| `sales.Qianniu.unbindEmployee` | call | call | call | call | - |
| `sales.Qianniu.unfreezeTrade` | call | call | call | call | - |
| `sales.Qianniu.updateTrade` | call | call | call | call | - |
| `sales.Qianniu.uploadRemark` | call | call | call | call | - |
| `sales.RawReserve.deliver` | call | call | call | call | - |
| `sales.RawTrade.deliverAll` | call | call | call | call | - |
| `sales.RawTrade.deliverSyncAllTrade` | call | call | call | call | - |
| `sales.RawTrade.deliverSyncOneTrade` | call | call | call | call | - |
| `sales.RawTrade.getRawTradeBrief` | call | call | call | call | - |
| `sales.RawTrade.jdEncrypt` | call | call | call | call | - |
| `sales.RawTrade.push` | call | call | call | call | - |
| `sales.RawTrade.pushAddressChange` | call | call | call | call | - |
| `sales.RawTrade.pushBuyerMessage` | call | call | call | call | - |
| `sales.RawTrade.pushCancel` | call | call | call | call | - |
| `sales.RawTrade.pushCancel2` | call | call | call | call | - |
| `sales.RawTrade.pushCancel3` | call | call | call | call | - |
| `sales.RawTrade.pushFenxiao` | call | call | call | call | - |
| `sales.RawTrade.pushGoodsChange` | call | call | call | call | - |
| `sales.RawTrade.pushRemark` | call | call | call | call | - |
| `sales.RawTrade.pushReserveOrder` | call | call | call | call | - |
| `sales.RawTrade.pushSelf2Convert` | call | call | call | call | - |
| `sales.RawTrade.pushSelf3` | call | call | call | call | - |
| `sales.RawTrade.pushSelf4` | call | call | call | call | - |
| `sales.RawTrade.pushSelfExt` | call | call | call | call | - |
| `sales.RawTrade.pushSelfExtEncrypt` | call | call | call | call | - |
| `sales.RawTrade.pushStatus` | call | call | call | call | - |
| `sales.RawTrade.queryTradeOrderLive` | page | page | page | page | - |
| `sales.RawTrade.searchHJY` | page | page | page | page | - |
| `sales.RawTrade.subOrderAdapter` | call | call | call | call | - |
| `sales.RawTrade.update` | call | call | call | call | - |
| `sales.RawTrade.urgeTradeDeliver` | call | call | call | call | - |
| `sales.StockSync.calcStockOther` | call | call | call | call | - |
| `sales.StockSync.calcStockWithAuth` | call | call | call | call | call |
| `sales.StockSync.changeStatus` | call | call | call | call | - |
| `sales.StockSync.delaySync` | call | call | call | call | - |
| `sales.StockSync.disableSync` | call | call | call | call | - |
| `sales.StockSync.getGoodsStockList` | call | call | call | call | - |
| `sales.StockSync.getNewGoodsStockList` | call | call | call | call | - |
| `sales.StockSync.getSelfWaitSyncIdList` | - | - | call | - | - |
| `sales.StockSync.getWaitSyncIdList` | call | call | call | call | - |
| `sales.StockSync.getWaitSyncIdListV2` | call | call | call | call | - |
| `sales.StockSync.getWaitSyncIdShopPairs` | call | call | call | call | - |
| `sales.StockSync.searchSyncFailRecord` | page | page | page | page | - |
| `sales.TradeCheck.checkByApi` | call | call | call | call | - |
| `sales.TradeEdit.batchDeleteTradeOrderByApi` | call | call | call | call | - |
| `sales.TradeEdit.batchInsertTradeOrderByApi` | call | call | call | call | - |
| `sales.TradeEdit.batchSuperCRMGift` | call | call | call | call | - |
| `sales.TradeEdit.cancelUnPayTrade` | call | call | call | call | - |
| `sales.TradeEdit.clearRevertByApi` | call | call | call | call | - |
| `sales.TradeEdit.freezeByApi` | call | call | call | call | - |
| `sales.TradeEdit.insertTradeOrder` | call | call | call | call | - |
| `sales.TradeEdit.modifyPrintRemark` | call | call | call | call | - |
| `sales.TradeEdit.modifyRemarkExt` | call | call | call | call | - |
| `sales.TradeEdit.singleReplaceGoodsByApi` | call | call | call | call | - |
| `sales.TradeEdit.toHandingPreorderExt` | call | call | call | call | - |
| `sales.TradeEdit.tradeModifyLimitInvoice` | call | call | call | call | - |
| `sales.TradeEdit.unFreezeByApi` | call | call | call | call | - |
| `sales.TradeEdit.updateTradeAddress` | call | call | call | call | - |
| `sales.TradeManual.reissueOrder` | call | call | call | call | - |
| `sales.TradePreorder.preorderToCheck` | call | call | call | call | - |
| `sales.TradeQuery.queryDelInfo` | page | page | page | page | - |
| `sales.TradeQuery.queryHwGbOrders` | page | page | page | page | - |
| `sales.TradeQuery.queryInsuranceDetail` | page | page | page | page | - |
| `sales.TradeQuery.queryOrderWithDetailExt` | page | page | page | page | - |
| `sales.TradeQuery.queryPddWithDetail` | page | page | page | page | - |
| `sales.TradeQuery.queryTradeOrderDetail` | call | call | call | call | - |
| `sales.TradeQuery.queryTradeWmsLog` | page | page | page | page | - |
| `sales.jit.JitPo.multiWarehouseChoise` | call | call | call | call | - |
| `setting.Additional.operation` | call | call | call | call | - |
| `setting.Employee.getByNo` | call | call | call | call | - |
| `setting.Employee.upload` | call | call | call | call | - |
| `setting.EmployeeRights.queryPartnerRights` | call | call | call | call | - |
| `setting.Logistics.logisticsWaybillHandle` | call | call | call | call | - |
| `setting.Logistics.salesList` | call | call | call | call | - |
| `setting.Logistics.salesListByIds` | call | call | call | call | - |
| `setting.Logistics.salesListByType` | call | call | call | call | - |
| `setting.Logistics.salesListForMyBindWarehouse` | call | call | call | call | - |
| `setting.Logistics.uploadCrossBorder` | call | call | call | call | - |
| `setting.MinProgram.openMinpService` | call | call | call | call | - |
| `setting.NewShop.get` | call | call | call | call | - |
| `setting.OpenApi.getOpenapiRightMap` | call | call | call | call | - |
| `setting.OpenApi.updateOpenApiServiceSetting` | call | call | call | call | - |
| `setting.OpenPlatform.checkSubscribeAuth` | call | call | call | call | - |
| `setting.OpenPlatform.create` | call | call | call | call | - |
| `setting.OpenPlatform.createPartnerAndAuth` | call | call | call | call | - |
| `setting.OpenPlatform.disable` | call | call | call | call | - |
| `setting.OpenPlatform.extensionTime` | call | call | call | call | - |
| `setting.OpenPlatform.getLogisticsSync` | call | call | call | call | - |
| `setting.OpenPlatform.getRawTrade` | call | call | call | call | - |
| `setting.OpenPlatform.getRawTradeDetail` | call | call | call | call | - |
| `setting.OpenPlatform.getSalesTrade` | call | call | call | call | - |
| `setting.OpenPlatform.getSalesTradeLogs` | call | call | call | call | - |
| `setting.OpenPlatform.getSalesTradeOrders` | call | call | call | call | - |
| `setting.OpenPlatform.getStockSync` | call | call | call | call | - |
| `setting.OpenPlatform.getStockoutLog` | call | call | call | call | - |
| `setting.OpenPlatform.getStockoutOrders` | call | call | call | call | - |
| `setting.OpenPlatform.operation` | call | call | call | call | - |
| `setting.OpenPlatform.queryAllStockMoveOrder` | call | call | call | call | - |
| `setting.OpenPlatform.queryDiff` | call | call | call | call | - |
| `setting.OpenPlatform.queryInfo` | call | call | call | call | - |
| `setting.OpenPlatform.queryNoSettle` | call | call | call | call | - |
| `setting.OpenPlatform.statOperatorAnalyze` | call | call | call | call | - |
| `setting.OpenPlatform.updateOpenapiLimit` | call | call | call | call | - |
| `setting.OpenPlatform.updateOpenapiRights` | call | call | call | call | - |
| `setting.PurchasePlatform.pushAccountAuth` | call | call | call | call | - |
| `setting.PurchaseProvider.query` | page | page | page | page | - |
| `setting.Shop.createOrUpdate` | call | call | call | call | - |
| `setting.Shop.downloadShopLogistics` | call | call | call | call | - |
| `setting.Shop.generateShopSecret` | call | call | call | call | - |
| `setting.Shop.get` | call | call | call | call | - |
| `setting.Shop.getAuth` | call | call | call | call | - |
| `setting.Shop.getByNo` | - | - | call | - | - |
| `setting.Shop.listByPlatform` | call | call | call | call | - |
| `setting.Shop.queryShopForPdk` | page | page | page | page | - |
| `setting.Shop.refreshShopAuth` | call | call | call | call | - |
| `setting.Shop.searchAll` | page | page | page | page | - |
| `setting.Shop.setAuth` | call | call | call | call | - |
| `setting.SysDataChange.manualFixOperaStatistic` | call | call | call | call | - |
| `setting.SysSetting.batchSet` | call | call | call | call | - |
| `setting.SysSetting.get` | call | call | call | call | - |
| `setting.SysSetting.getValueAddedService` | call | call | call | call | - |
| `setting.SysSetting.openAssistant` | call | call | call | call | - |
| `setting.SysSetting.setInternalApp` | call | call | call | call | - |
| `setting.Tag.insertTag` | call | call | call | call | - |
| `setting.UcAgentPush.pushAgentGoodsDeleteResult` | call | call | call | call | - |
| `setting.UcAgentPush.pushAgentGoodsMappingResult` | call | call | call | call | - |
| `setting.UcAgentPush.pushAgentGoodsResult` | call | call | call | call | - |
| `setting.UcAgentPush.pushAgentShop` | call | call | call | call | - |
| `setting.UcAgentPush.pushAgentSuiteResult` | call | call | call | call | - |
| `setting.UcAgentPush.queryInventory` | call | call | call | call | - |
| `setting.Warehouse.createOrUpdate` | call | call | call | call | - |
| `setting.Warehouse.list` | call | call | call | call | - |
| `setting.Warehouse.listAutoFlow` | call | call | call | call | - |
| `setting.Warehouse.listByRequire` | call | call | call | call | - |
| `setting.Warehouse.sameExtWarehouseNoList` | call | call | call | call | - |
| `setting.Warehouse.searchAll` | page | page | page | page | - |
| `setting.Warehouse.transferList` | call | call | call | call | - |
| `setting.WarehousePosition.uploadCrossBorderPosition` | call | call | call | call | - |
| `setting.WarehousePosition.uploadCrossBorderZone` | call | call | call | call | - |
| `setting.gxmd.GxmdRelation.yxkAddCharge` | call | call | call | call | - |
| `setting.gxmd.GxmdRelation.yxkCooperation` | call | call | call | call | - |
| `setting.gxmd.GxmdRelation.yxkOrderPush` | call | call | call | call | - |
| `setting.gxmd.GxmdRelation.yxkOrderRecyclePush` | call | call | call | call | - |
| `setting.gxmd.GxmdRelation.yxkOrderResultPush` | call | call | call | call | - |
| `setting.strategy.GiftRule.querySendGiftOrder` | page | page | page | page | - |
| `setting.strategy.ShopSkuPaidRule.createByApi` | call | call | call | call | - |
| `setting.strategy.Strategy.addDelayStrage` | call | call | call | call | - |
| `setting.strategy.Strategy.deleteDelayStrage` | call | call | call | call | - |
| `setting.strategy.Strategy.getDelayStrategy` | page | page | page | page | - |
| `setting.strategy.Strategy.updateDelayStrage` | call | call | call | call | - |
| `statistic.AdvanceAnalysisStatistic.statCollect` | call | call | call | call | - |
| `statistic.AdvanceAnalysisStatistic.statDailySell` | call | call | call | call | - |
| `statistic.GoodsSendStatistic.searchLogisticsTrace` | page | page | page | page | - |
| `statistic.StaSysLog.downloadLog` | call | call | call | call | - |
| `statistic.StaTradeAnalysis.staRefundCollect` | page | page | page | page | - |
| `statistic.StaTradeFlowChartLog.detailQuery` | call | call | call | call | - |
| `statistic.StaTradeGatherLack.apiGetTradeGatherInfoBySpecWarehouse` | page | page | page | page | - |
| `statistic.StaTradeGatherLack.apiStartStaTradeGatherLack` | call | call | call | call | - |
| `statistic.StatSalesStatistic.searchRefund` | page | page | page | page | - |
| `statistic.StatSalesStatistic.searchSales` | page | page | page | page | - |
| `statistic.StatSalesStatistic.searchStatisticsConsign` | page | page | page | page | - |
| `statistic.StatSalesStatistic.searchStatisticsPay` | page | page | page | page | - |
| `statistic.StatSalesStatistic.searchStatisticsTrade` | page | page | page | page | - |
| `statistic.StatSalesStatistic.singleProductSalesDaySta` | page | page | page | page | - |
| `statistic.StatSalesStatistic.statSalesBySpecShopWarehouse` | page | page | page | page | page |
| `system.Core.getMyIP` | - | - | call | - | - |
| `system.Core.now` | call | call | call | call | call |
| `system.ScriptExtension.cancelExtension` | call | call | call | call | - |
| `system.ScriptExtension.extendExtension` | call | call | call | call | - |
| `system.Service.getPrintServiceListApi` | call | call | call | call | - |
| `system.Service.printByServiceApi` | call | call | call | call | - |
| `system.Service.printByServiceApiByPickNo` | call | call | call | call | - |
| `system.Service.printByServiceApiOld` | call | call | call | call | - |
| `system.Service.sendMessageNew` | call | call | call | call | - |
| `system.Service.sendNoticeMessage` | call | call | call | call | - |
| `system.Service.sendSatisfactionSurveyMessage` | call | call | call | call | - |
| `wms.GoodsPack.batchCreate` | call | call | call | call | - |
| `wms.GoodsPack.bindPack` | call | call | call | call | - |
| `wms.GoodsPack.createSnPack` | call | call | call | call | - |
| `wms.GoodsPack.queryPackNoDetail` | page | page | page | page | - |
| `wms.GoodsPack.queryPackSns` | call | call | call | call | - |
| `wms.GoodsPack.unbindPack` | call | call | call | call | - |
| `wms.GoodsPack.unbindSn` | call | call | call | call | - |
| `wms.GoodsSN.batchCreateByApi` | call | call | call | call | - |
| `wms.MoveOrder.queryStockMoveTraceOrder` | call | call | call | call | - |
| `wms.StockSpec.batchCheckAndPickMoreResultApi` | call | call | call | call | - |
| `wms.StockSpec.queryAll` | page | page | page | page | page |
| `wms.StockSpec.queryDefaultPosition` | call | call | call | call | - |
| `wms.StockSpec.querySpecContailsZeroStockAndPickApi` | call | call | call | call | - |
| `wms.StockSpec.queryStockNumForWarehouse` | call | call | call | call | - |
| `wms.StockSpec.queryWmsExpireWithDetail` | page | page | page | page | - |
| `wms.StockSpec.searchByPartner` | page | page | page | page | - |
| `wms.StockSpec.syncPositionStockSpec` | call | call | call | call | - |
| `wms.outer.OuterSyncStock.queryOuterStockInDetail` | page | page | page | page | - |
| `wms.outer.OuterSyncStock.queryOuterStockOutDetail` | page | page | page | - | - |
| `wms.outer.OuterTransfer.create` | call | call | call | call | - |
| `wms.stockdefect.DefectChange.createByApi` | call | call | call | call | - |
| `wms.stockdefect.DefectChange.createCommitStockout` | call | call | call | call | - |
| `wms.stockin.JitRefund.create` | call | call | call | call | - |
| `wms.stockin.Other.create` | call | call | call | call | - |
| `wms.stockin.PreStockin.returnToWarehouseDetailBack` | call | call | call | call | - |
| `wms.stockin.PreStockin.xSearch` | page | page | page | page | - |
| `wms.stockin.Refund.createByStockoutNo` | call | call | call | call | - |
| `wms.stockin.Refund.queryRefundSummary` | call | call | call | call | - |
| `wms.stockin.Refund.queryWithDetailOriginalTid` | page | page | page | page | - |
| `wms.stockin.Refund.queryWithDetailSettlePrice` | page | page | page | page | - |
| `wms.stockin.Refund.updateByApi` | call | call | call | call | - |
| `wms.stockin.SmartRefund.createExt` | call | call | call | call | - |
| `wms.stockin.Transfer.create` | call | call | call | call | - |
| `wms.stockother.In.pushConvert` | call | call | call | call | - |
| `wms.stockother.Out.pushToWms` | call | call | call | - | - |
| `wms.stockother.Out.pushZhongxin3` | call | call | call | - | - |
| `wms.stockother.OutQuery.queryWithDetailZhongxin3` | page | page | page | - | - |
| `wms.stockout.Base.getStockoutDetailPos` | page | page | page | page | - |
| `wms.stockout.JitOrder.jitWavePickSpec` | call | call | call | call | - |
| `wms.stockout.Other.create` | call | call | call | call | - |
| `wms.stockout.Pack.queryWithDetail` | page | page | page | page | - |
| `wms.stockout.Sales.ascpIndustryEcology` | call | call | call | call | - |
| `wms.stockout.Sales.consignByApi` | call | call | call | call | - |
| `wms.stockout.Sales.extIntercept` | call | call | call | call | - |
| `wms.stockout.Sales.getSalesAndRawOrderList` | call | call | call | call | - |
| `wms.stockout.Sales.onceWeighingByTid` | call | call | call | call | - |
| `wms.stockout.Sales.queryIntercept` | call | call | call | call | - |
| `wms.stockout.Sales.queryOmsSaleOrderInfo` | call | call | call | call | - |
| `wms.stockout.Sales.queryPddWithDetail` | page | page | page | page | - |
| `wms.stockout.Sales.querySalesSNBatchDetail` | page | page | page | page | - |
| `wms.stockout.Sales.queryWithDetailOriginalTid` | page | page | page | page | - |
| `wms.stockout.Sales.queryWithDetailSettlePrice` | page | page | page | page | - |
| `wms.stockout.Sales.registerPackager` | call | call | call | call | - |
| `wms.stockout.Sales.saveStockoutSortProgressAndConfirmByApi` | call | call | call | call | - |
| `wms.stockout.Sales.searchWmsPackBoxWaybill` | page | page | page | page | - |
| `wms.stockout.Sales.singleConsign` | call | call | call | call | - |
| `wms.stockout.Sales.sortConfirmByApi` | call | call | call | call | - |
| `wms.stockout.Sales.startSortAndFetchByApi` | call | call | call | call | - |
| `wms.stockout.Sales.tenantOrderRecharge` | call | call | call | call | - |
| `wms.stockout.Sales.updateLogisticsTrace` | call | call | call | call | - |
| `wms.stockout.Sales.weighing` | call | call | call | call | - |
| `wms.stockout.Sales.weighingExtKg` | call | call | call | call | - |
| `wms.stockout.Sales.wmsConfirmSalesOut` | call | call | call | call | - |
| `wms.stockout.Sales.wmsLogisticsSync` | call | call | call | call | - |
| `wms.stockout.SalesDetailWeight.weight` | call | call | call | call | - |
| `wms.stockout.SalesPick.getContainerStatus` | call | call | call | call | - |
| `wms.stockout.Transfer.create` | call | call | call | call | - |
| `wms.stocktransfer.Edit.create` | call | call | call | call | - |
| `wms.stocktransfer.Manage.confirmTransferIn` | call | call | call | call | - |
| `wms.stocktransfer.Manage.confirmTransferOut` | call | call | call | call | - |
| `wms.stocktransfer.Manage.stockInOutCheck` | call | call | call | call | - |
| `xstockaccountslice.ExtStockAccountSlice.getAll` | - | - | - | page | - |
