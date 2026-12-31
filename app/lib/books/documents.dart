import '../api/generated/api.dart';
import '../l10n/app_localizations.dart';
import 'document_form.dart';

DocumentForm purchaseForm(AppLocalizations l) => DocumentForm(
  title: l.newPurchase,
  parts: [
    Part('company_id', l.company, Input.company),
    Part('godown_id', l.godown, Input.godown),
    Part('reference', l.invoiceNumber, Input.text),
    Part('invoice_total', l.invoiceTotal, Input.money),
  ],
  lines: [
    Part('product_id', l.product, Input.product),
    Part('quantity', l.piecesBilled, Input.count),
    Part('unit_cost', l.costPerPiece, Input.money),
    Part('free', l.piecesFree, Input.count, required: false),
    Part('damaged', l.piecesDamaged, Input.count, required: false),
  ],
  send: (api, tenant, body) async =>
      api.tenant.createPurchase(xTenantId: tenant, body: PurchaseFields$Request.fromJson(body)),
);

DocumentForm paymentForm(AppLocalizations l) => DocumentForm(
  title: l.newPayment,
  parts: [
    Part('company_id', l.company, Input.company),
    Part('from', l.paidFrom, Input.source),
    Part('amount', l.amount, Input.money),
    Part('reference', l.reference, Input.text, required: false),
  ],
  send: (api, tenant, body) async =>
      api.tenant.createPayment(xTenantId: tenant, body: PaymentFields$Request.fromJson(body)),
);

DocumentForm returnForm(AppLocalizations l) => DocumentForm(
  title: l.newReturn,
  parts: [
    Part('company_id', l.company, Input.company),
    Part('godown_id', l.godown, Input.godown),
    Part('credit', l.creditAmount, Input.money),
    Part('reference', l.reference, Input.text, required: false),
  ],
  lines: [
    Part('product_id', l.product, Input.product),
    Part('bucket', l.condition, Input.bucket),
    Part('quantity', l.pieces, Input.count),
  ],
  send: (api, tenant, body) async =>
      api.tenant.createPurchaseReturn(xTenantId: tenant, body: ReturnFields$Request.fromJson(body)),
);

DocumentForm adjustForm(AppLocalizations l) => DocumentForm(
  title: l.adjustStock,
  parts: [
    Part('product_id', l.product, Input.product),
    Part('godown_id', l.godown, Input.godown),
    Part('bucket', l.condition, Input.bucket),
    Part('change', l.stockChange, Input.change),
    Part('reason', l.reason, Input.text),
  ],
  send: (api, tenant, body) async =>
      api.tenant.createStockAdjustment(xTenantId: tenant, body: AdjustFields$Request.fromJson(body)),
);

DocumentForm moveForm(AppLocalizations l) => DocumentForm(
  title: l.moveStock,
  parts: [
    Part('product_id', l.product, Input.product),
    Part('from_godown_id', l.fromGodown, Input.godown),
    Part('from_bucket', l.fromCondition, Input.bucket),
    Part('to_godown_id', l.toGodown, Input.godown),
    Part('to_bucket', l.toCondition, Input.bucket),
    Part('quantity', l.pieces, Input.count),
    Part('reason', l.reason, Input.text, required: false),
  ],
  send: (api, tenant, body) async =>
      api.tenant.createStockMove(xTenantId: tenant, body: MoveFields$Request.fromJson(body)),
);

DocumentForm reverseForm(AppLocalizations l, String id) => DocumentForm(
  title: l.reverse,
  parts: [Part('reason', l.reason, Input.text)],
  send: (api, tenant, body) async =>
      api.tenant.reverseDocument(xTenantId: tenant, id: id, body: ReverseInputBody$Request.fromJson(body)),
);
