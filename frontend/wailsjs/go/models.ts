export namespace auth {
	
	export class UserResource {
	    id: number;
	    fullName: string;
	    initials: string;
	    roleName: string;
	
	    static createFrom(source: any = {}) {
	        return new UserResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.fullName = source["fullName"];
	        this.initials = source["initials"];
	        this.roleName = source["roleName"];
	    }
	}
	export class SessionResource {
	    user: UserResource;
	    permissions: string[];
	    idleTimeoutMinutes: number;
	    lockOnSuspend: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SessionResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.user = this.convertValues(source["user"], UserResource);
	        this.permissions = source["permissions"];
	        this.idleTimeoutMinutes = source["idleTimeoutMinutes"];
	        this.lockOnSuspend = source["lockOnSuspend"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class StoreSessionRequest {
	    documentNumber: string;
	    pin: string;
	
	    static createFrom(source: any = {}) {
	        return new StoreSessionRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.documentNumber = source["documentNumber"];
	        this.pin = source["pin"];
	    }
	}

}

export namespace cashmovements {
	
	export class CashMovementResource {
	    id: number;
	    createdAt: string;
	    type: string;
	    categoryId: number;
	    categoryName: string;
	    amount: number;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new CashMovementResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.createdAt = source["createdAt"];
	        this.type = source["type"];
	        this.categoryId = source["categoryId"];
	        this.categoryName = source["categoryName"];
	        this.amount = source["amount"];
	        this.note = source["note"];
	    }
	}
	export class CategoryResource {
	    id: number;
	    type: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new CategoryResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	        this.name = source["name"];
	    }
	}
	export class StoreCashMovementRequest {
	    categoryId: number;
	    amount: number;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new StoreCashMovementRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.categoryId = source["categoryId"];
	        this.amount = source["amount"];
	        this.note = source["note"];
	    }
	}

}

export namespace catalog {
	
	export class CategoryResource {
	    id: number;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new CategoryResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	    }
	}
	export class ProductResource {
	    id: number;
	    categoryId: number;
	    barcode: string;
	    name: string;
	    shortName: string;
	    price: number;
	    icon: string;
	    tone: string;
	    imagePath?: string;
	
	    static createFrom(source: any = {}) {
	        return new ProductResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.categoryId = source["categoryId"];
	        this.barcode = source["barcode"];
	        this.name = source["name"];
	        this.shortName = source["shortName"];
	        this.price = source["price"];
	        this.icon = source["icon"];
	        this.tone = source["tone"];
	        this.imagePath = source["imagePath"];
	    }
	}
	export class SuggestProductsRequest {
	    productIdsInCart: number[];
	
	    static createFrom(source: any = {}) {
	        return new SuggestProductsRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.productIdsInCart = source["productIdsInCart"];
	    }
	}

}

export namespace returns {
	
	export class InvoiceItemResource {
	    id: number;
	    productId: number;
	    productName: string;
	    icon: string;
	    tone: string;
	    unitPrice: number;
	    quantity: number;
	    returnedQuantity: number;
	
	    static createFrom(source: any = {}) {
	        return new InvoiceItemResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.productId = source["productId"];
	        this.productName = source["productName"];
	        this.icon = source["icon"];
	        this.tone = source["tone"];
	        this.unitPrice = source["unitPrice"];
	        this.quantity = source["quantity"];
	        this.returnedQuantity = source["returnedQuantity"];
	    }
	}
	export class InvoiceResource {
	    id: number;
	    invoiceNumber: string;
	    createdAt: string;
	    paymentMethod: string;
	    customerName: string;
	    paymentReference: string;
	    transferPlatform: string;
	    items: InvoiceItemResource[];
	    total: number;
	    returnDeadline: string;
	    isReturnable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new InvoiceResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.invoiceNumber = source["invoiceNumber"];
	        this.createdAt = source["createdAt"];
	        this.paymentMethod = source["paymentMethod"];
	        this.customerName = source["customerName"];
	        this.paymentReference = source["paymentReference"];
	        this.transferPlatform = source["transferPlatform"];
	        this.items = this.convertValues(source["items"], InvoiceItemResource);
	        this.total = source["total"];
	        this.returnDeadline = source["returnDeadline"];
	        this.isReturnable = source["isReturnable"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RecentInvoiceResource {
	    invoiceNumber: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new RecentInvoiceResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.invoiceNumber = source["invoiceNumber"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class ReturnPolicyResource {
	    windowDays: number;
	
	    static createFrom(source: any = {}) {
	        return new ReturnPolicyResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.windowDays = source["windowDays"];
	    }
	}
	export class SaleReturnItemRequest {
	    saleItemId: number;
	    quantity: number;
	
	    static createFrom(source: any = {}) {
	        return new SaleReturnItemRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.saleItemId = source["saleItemId"];
	        this.quantity = source["quantity"];
	    }
	}
	export class SaleReturnResource {
	    id: number;
	    createdAt: string;
	    invoiceNumber: string;
	    total: number;
	    reason: string;
	    itemCondition: string;
	    refundMethod: string;
	
	    static createFrom(source: any = {}) {
	        return new SaleReturnResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.createdAt = source["createdAt"];
	        this.invoiceNumber = source["invoiceNumber"];
	        this.total = source["total"];
	        this.reason = source["reason"];
	        this.itemCondition = source["itemCondition"];
	        this.refundMethod = source["refundMethod"];
	    }
	}
	export class StoreSaleReturnRequest {
	    items: SaleReturnItemRequest[];
	    reason: string;
	    itemCondition: string;
	    refundMethod: string;
	
	    static createFrom(source: any = {}) {
	        return new StoreSaleReturnRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], SaleReturnItemRequest);
	        this.reason = source["reason"];
	        this.itemCondition = source["itemCondition"];
	        this.refundMethod = source["refundMethod"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace sales {
	
	export class PaymentsRequest {
	    cash: number;
	    card: number;
	    transfer: number;
	
	    static createFrom(source: any = {}) {
	        return new PaymentsRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cash = source["cash"];
	        this.card = source["card"];
	        this.transfer = source["transfer"];
	    }
	}
	export class SaleItemRequest {
	    productId: number;
	    quantity: number;
	
	    static createFrom(source: any = {}) {
	        return new SaleItemRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.productId = source["productId"];
	        this.quantity = source["quantity"];
	    }
	}
	export class StoreSaleRequest {
	    items: SaleItemRequest[];
	    paymentMethod: string;
	    payments: PaymentsRequest;
	    cashReceived: number;
	    paymentReference: string;
	    transferPlatform: string;
	
	    static createFrom(source: any = {}) {
	        return new StoreSaleRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], SaleItemRequest);
	        this.paymentMethod = source["paymentMethod"];
	        this.payments = this.convertValues(source["payments"], PaymentsRequest);
	        this.cashReceived = source["cashReceived"];
	        this.paymentReference = source["paymentReference"];
	        this.transferPlatform = source["transferPlatform"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class StoredSaleResource {
	    invoiceNumber: string;
	    total: number;
	    changeGiven: number;
	    nextInvoiceNumber: string;
	
	    static createFrom(source: any = {}) {
	        return new StoredSaleResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.invoiceNumber = source["invoiceNumber"];
	        this.total = source["total"];
	        this.changeGiven = source["changeGiven"];
	        this.nextInvoiceNumber = source["nextInvoiceNumber"];
	    }
	}

}

export namespace shifts {
	
	export class CashierResource {
	    id: number;
	    name: string;
	    initials: string;
	
	    static createFrom(source: any = {}) {
	        return new CashierResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.initials = source["initials"];
	    }
	}
	export class CloseShiftRequest {
	    quantityByDenomination: Record<number, number>;
	    coinsCounted: number;
	    nextFloat: number;
	
	    static createFrom(source: any = {}) {
	        return new CloseShiftRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.quantityByDenomination = source["quantityByDenomination"];
	        this.coinsCounted = source["coinsCounted"];
	        this.nextFloat = source["nextFloat"];
	    }
	}
	export class ClosingAuditResource {
	    shiftId: number;
	    registerName: string;
	    closedAt: string;
	    cashExpected: number;
	    cashCounted: number;
	    cashDifference: number;
	    openingFloat: number;
	    cashSales: number;
	    cashIn: number;
	    cashOut: number;
	    cashRefunds: number;
	    cardTotal: number;
	    transferTotal: number;
	    nextFloat: number;
	    cashToDeliver: number;
	
	    static createFrom(source: any = {}) {
	        return new ClosingAuditResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.shiftId = source["shiftId"];
	        this.registerName = source["registerName"];
	        this.closedAt = source["closedAt"];
	        this.cashExpected = source["cashExpected"];
	        this.cashCounted = source["cashCounted"];
	        this.cashDifference = source["cashDifference"];
	        this.openingFloat = source["openingFloat"];
	        this.cashSales = source["cashSales"];
	        this.cashIn = source["cashIn"];
	        this.cashOut = source["cashOut"];
	        this.cashRefunds = source["cashRefunds"];
	        this.cardTotal = source["cardTotal"];
	        this.transferTotal = source["transferTotal"];
	        this.nextFloat = source["nextFloat"];
	        this.cashToDeliver = source["cashToDeliver"];
	    }
	}
	export class OpenShiftRequest {
	    registerId: number;
	    openingFloat: number;
	    openingNote: string;
	
	    static createFrom(source: any = {}) {
	        return new OpenShiftRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.registerId = source["registerId"];
	        this.openingFloat = source["openingFloat"];
	        this.openingNote = source["openingNote"];
	    }
	}
	export class RegisterResource {
	    id: number;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new RegisterResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	    }
	}
	export class ShiftRefundsResource {
	    cash: number;
	    card: number;
	    transfer: number;
	
	    static createFrom(source: any = {}) {
	        return new ShiftRefundsResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cash = source["cash"];
	        this.card = source["card"];
	        this.transfer = source["transfer"];
	    }
	}
	export class ShiftTotalsResource {
	    tickets: number;
	    sales: number;
	    cash: number;
	    card: number;
	    transfer: number;
	
	    static createFrom(source: any = {}) {
	        return new ShiftTotalsResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tickets = source["tickets"];
	        this.sales = source["sales"];
	        this.cash = source["cash"];
	        this.card = source["card"];
	        this.transfer = source["transfer"];
	    }
	}
	export class ShiftResource {
	    id: number;
	    registerId: number;
	    registerName: string;
	    cashier: CashierResource;
	    openedAt: string;
	    openingFloat: number;
	    salesGoal: number;
	    openingNote: string;
	    totals: ShiftTotalsResource;
	    refunds: ShiftRefundsResource;
	
	    static createFrom(source: any = {}) {
	        return new ShiftResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.registerId = source["registerId"];
	        this.registerName = source["registerName"];
	        this.cashier = this.convertValues(source["cashier"], CashierResource);
	        this.openedAt = source["openedAt"];
	        this.openingFloat = source["openingFloat"];
	        this.salesGoal = source["salesGoal"];
	        this.openingNote = source["openingNote"];
	        this.totals = this.convertValues(source["totals"], ShiftTotalsResource);
	        this.refunds = this.convertValues(source["refunds"], ShiftRefundsResource);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RegisterStatusResource {
	    shift?: ShiftResource;
	    lastClosing?: ClosingAuditResource;
	    nextShiftId: number;
	    suggestedOpeningFloat: number;
	
	    static createFrom(source: any = {}) {
	        return new RegisterStatusResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.shift = this.convertValues(source["shift"], ShiftResource);
	        this.lastClosing = this.convertValues(source["lastClosing"], ClosingAuditResource);
	        this.nextShiftId = source["nextShiftId"];
	        this.suggestedOpeningFloat = source["suggestedOpeningFloat"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	

}

