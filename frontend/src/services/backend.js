// Single entry point to the backend. Stores import ONLY from here.
//
// It re-exports backend.wails.js, the Go services bound by Wails. Any other
// implementation must expose exactly these functions.
import * as implementation from './backend.wails.js'

export const {
  // Session
  login,
  getSession,
  touchSession,
  logout,
  onSessionLocked,
  // Catalog
  listCategories,
  listProducts,
  suggestProducts,
  // Shifts
  getRegisterStatus,
  listRegisters,
  listDenominations,
  openShift,
  closeShift,
  // Sales
  getNextInvoiceNumber,
  listTransferPlatforms,
  createSale,
  // Cash movements
  listCashMovementCategories,
  listCashMovements,
  createCashMovement,
  // Sale returns
  listReturnReasons,
  getReturnPolicy,
  listRecentInvoices,
  findInvoice,
  listSaleReturns,
  createSaleReturn,
} = implementation
