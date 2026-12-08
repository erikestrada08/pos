// Backend implementation over the Go services bound by Wails.
// Each function keeps the contract of backend.js: plain objects with camelCase
// fields, money as integer pesos. Go domain errors arrive as JSON text
// ({ code, message }) and are turned into Error(message) with a `code`.

import { EventsOn } from '../../wailsjs/runtime/runtime'
import * as SessionService from '../../wailsjs/go/auth/SessionService'
import * as CategoryService from '../../wailsjs/go/catalog/CategoryService'
import * as ProductService from '../../wailsjs/go/catalog/ProductService'
import * as ProductSuggestionService from '../../wailsjs/go/catalog/ProductSuggestionService'
import * as RegisterStatusService from '../../wailsjs/go/shifts/RegisterStatusService'
import * as RegisterService from '../../wailsjs/go/shifts/RegisterService'
import * as DenominationService from '../../wailsjs/go/shifts/DenominationService'
import * as ShiftService from '../../wailsjs/go/shifts/ShiftService'
import * as InvoiceNumberService from '../../wailsjs/go/sales/InvoiceNumberService'
import * as TransferPlatformService from '../../wailsjs/go/sales/TransferPlatformService'
import * as SaleService from '../../wailsjs/go/sales/SaleService'
import * as CashMovementCategoryService from '../../wailsjs/go/cashmovements/CashMovementCategoryService'
import * as CashMovementService from '../../wailsjs/go/cashmovements/CashMovementService'
import * as ReturnReasonService from '../../wailsjs/go/returns/ReturnReasonService'
import * as ReturnPolicyService from '../../wailsjs/go/returns/ReturnPolicyService'
import * as InvoiceService from '../../wailsjs/go/returns/InvoiceService'
import * as SaleReturnService from '../../wailsjs/go/returns/SaleReturnService'

const DEFAULT_RECENT_INVOICES = 5
const SESSION_LOCKED_EVENT = 'session:locked'

function parseDomainError(text) {
  try {
    const parsed = JSON.parse(text)
    return parsed && typeof parsed.message === 'string' ? parsed : null
  } catch {
    return null
  }
}

function toFrontendError(rejection) {
  const text = typeof rejection === 'string' ? rejection : rejection?.message ?? String(rejection)
  const domainError = parseDomainError(text)
  const error = new Error(domainError ? domainError.message : text)
  if (domainError) error.code = domainError.code
  return error
}

async function call(pendingResult) {
  try {
    return await pendingResult
  } catch (rejection) {
    throw toFrontendError(rejection)
  }
}

// ---------------------------------------------------------------------------
// Session
// ---------------------------------------------------------------------------

export function login({ documentNumber, pin }) {
  return call(SessionService.Store({ documentNumber: String(documentNumber ?? ''), pin: String(pin ?? '') }))
}

export function getSession() {
  return call(SessionService.Show())
}

export function touchSession() {
  return call(SessionService.Update())
}

export function logout() {
  return call(SessionService.Destroy())
}

/** Escucha los bloqueos que avisa el backend (p. ej. "suspend"). Devuelve la función para dejar de escuchar. */
export function onSessionLocked(handler) {
  return EventsOn(SESSION_LOCKED_EVENT, handler)
}

// ---------------------------------------------------------------------------
// Catalog
// ---------------------------------------------------------------------------

export function listCategories() {
  return call(CategoryService.Index())
}

export function listProducts() {
  return call(ProductService.Index())
}

export function suggestProducts(productIdsInCart) {
  return call(ProductSuggestionService.Index({ productIdsInCart: [...productIdsInCart] }))
}

// ---------------------------------------------------------------------------
// Shifts
// ---------------------------------------------------------------------------

export function getRegisterStatus() {
  return call(RegisterStatusService.Show())
}

export function listRegisters() {
  return call(RegisterService.Index())
}

export function listDenominations() {
  return call(DenominationService.Index())
}

export function openShift({ registerId, openingFloat, openingNote }) {
  return call(ShiftService.Store({ registerId, openingFloat, openingNote: openingNote || '' }))
}

export function closeShift({ quantityByDenomination, coinsCounted, nextFloat }) {
  return call(ShiftService.Update({ quantityByDenomination: quantityByDenomination || {}, coinsCounted, nextFloat }))
}

// ---------------------------------------------------------------------------
// Sales
// ---------------------------------------------------------------------------

export function getNextInvoiceNumber() {
  return call(InvoiceNumberService.Show())
}

export function listTransferPlatforms() {
  return call(TransferPlatformService.Index())
}

export function createSale({ items, paymentMethod, payments, cashReceived = 0, paymentReference = '', transferPlatform = '' }) {
  return call(
    SaleService.Store({
      items: items.map((item) => ({ productId: item.productId, quantity: item.quantity })),
      paymentMethod,
      payments: { cash: payments.cash || 0, card: payments.card || 0, transfer: payments.transfer || 0 },
      cashReceived,
      paymentReference,
      transferPlatform,
    }),
  )
}

// ---------------------------------------------------------------------------
// Cash movements
// ---------------------------------------------------------------------------

export function listCashMovementCategories() {
  return call(CashMovementCategoryService.Index())
}

export function listCashMovements() {
  return call(CashMovementService.Index())
}

export function createCashMovement({ categoryId, amount, note }) {
  return call(CashMovementService.Store({ categoryId, amount, note: note || '' }))
}

// ---------------------------------------------------------------------------
// Sale returns
// ---------------------------------------------------------------------------

export function getReturnPolicy() {
  return call(ReturnPolicyService.Show())
}

export function listReturnReasons() {
  return call(ReturnReasonService.Index())
}

export function listRecentInvoices(limit = DEFAULT_RECENT_INVOICES) {
  return call(InvoiceService.Index(limit))
}

export function findInvoice(searchText) {
  return call(InvoiceService.Show(String(searchText ?? '')))
}

export function listSaleReturns() {
  return call(SaleReturnService.Index())
}

export function createSaleReturn({ items, reason, itemCondition, refundMethod }) {
  return call(
    SaleReturnService.Store({
      items: items.map((item) => ({ saleItemId: item.saleItemId, quantity: item.quantity })),
      reason,
      itemCondition,
      refundMethod,
    }),
  )
}
