export class UnhandledCaseError extends Error {
    constructor(message: string) {
        super(message);
        this.name = "UnhandledCaseError";
        Object.setPrototypeOf(this, UnhandledCaseError.prototype);
    }
}

export class NotImplementedError extends Error {
    constructor(message: string) {
        super(message);
        this.name = "NotImplementedError";
        Object.setPrototypeOf(this, NotImplementedError.prototype);
    }
}
