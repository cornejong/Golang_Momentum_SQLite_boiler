import React, { ReactNode } from "react";

export type ApplicationEnvironment = "development" | "staging" | "production";

interface ErrorBoundaryProps {
    applicationEnvironment: ApplicationEnvironment;
    children: ReactNode;
}

interface ErrorBoundaryState {
    applicationEnvironment: ApplicationEnvironment;
    hasError: boolean;
    error: Error | null;
    errorInfo: React.ErrorInfo | null;
    showReportButton: boolean;
}

class ApplicationErrorBoundary extends React.Component<ErrorBoundaryProps, ErrorBoundaryState> {
    constructor(props: ErrorBoundaryProps) {
        super(props);
        this.state = {
            applicationEnvironment: props.applicationEnvironment,
            hasError: false,
            error: null,
            errorInfo: null,
            showReportButton: false,
        };
    }

    static getDerivedStateFromError(error: Error): Partial<ErrorBoundaryState> {
        return { hasError: true, error };
    }

    componentDidCatch(error: Error, errorInfo: React.ErrorInfo): void {
        this.setState({ errorInfo });
        this.logErrorToStorage(error);
        const errorCount = this.getErrorCountFromStorage(error);
        if (errorCount >= 2) {
            this.setState({ showReportButton: true });
        }
    }

    logErrorToStorage(error: Error): void {
        const errorLog: Record<string, number> = JSON.parse(localStorage.getItem("errorLog") || "{}");
        const errorMessage = error.message;
        const currentCount = errorLog[errorMessage] || 0;

        errorLog[errorMessage] = currentCount + 1;
        localStorage.setItem("errorLog", JSON.stringify(errorLog));
    }

    getErrorCountFromStorage(error: Error): number {
        const errorLog: Record<string, number> = JSON.parse(localStorage.getItem("errorLog") || "{}");
        const errorMessage = error.message;
        return errorLog[errorMessage] || 0;
    }

    handleReportIssue = (): void => {
        alert("Issue reported. Thank you for helping us improve!");
        // Here, you could send the error report to a server or logging service
    };

    handleGoBack = (): void => {
        window.history.back();
    };

    handleGoHome = (): void => {
        window.location.href = "/";
    };

    render() {
        if (this.state.hasError) {
            return (
                <div style={styles.container}>
                    <div style={styles.card}>
                        <h1 style={styles.title}>Oops! Something went wrong.</h1>
                        <p style={styles.subtitle}>
                            {this.state.error ? this.state.error.message : "An unexpected error occurred."}
                        </p>

                        {this.state.applicationEnvironment !== "production" && (
                            <div style={styles.debugContainer}>
                                <h2 style={styles.debugTitle}>Debug Information</h2>
                                <pre style={styles.debugDetails}>
                                    {this.state.error && this.state.error.message}
                                    {"\n"}
                                    {this.state.errorInfo && this.state.errorInfo.componentStack}
                                </pre>
                            </div>
                        )}

                        <div style={styles.buttonGroup}>
                            <button style={styles.button} onClick={this.handleGoBack}>
                                Go Back
                            </button>
                            <button style={styles.buttonPrimary} onClick={this.handleGoHome}>
                                Go to Homepage
                            </button>
                            {this.state.showReportButton && (
                                <button style={styles.buttonSecondary} onClick={this.handleReportIssue}>
                                    Report Issue
                                </button>
                            )}
                        </div>
                    </div>
                </div>
            );
        }

        return this.props.children;
    }
}
const styles = {
    container: {
        display: "flex",
        justifyContent: "center",
        alignItems: "center",
        minHeight: "100vh",
        backgroundColor: "#f5f5f7",
        padding: "20px",
        fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif",
    },
    card: {
        backgroundColor: "#ffffff",
        padding: "40px",
        borderRadius: "16px",
        boxShadow: "0px 10px 30px rgba(0, 0, 0, 0.1)",
        textAlign: "center" as const,
        maxWidth: "500px",
        width: "100%",
    },
    title: {
        fontSize: "24px",
        fontWeight: 600,
        color: "#1c1c1e",
        marginBottom: "16px",
    },
    subtitle: {
        fontSize: "16px",
        color: "#666666",
        marginBottom: "32px",
        lineHeight: 1.5,
    },
    debugContainer: {
        marginTop: "24px",
        backgroundColor: "#f2f2f7",
        borderRadius: "12px",
        padding: "16px",
        textAlign: "left" as const,
    },
    debugTitle: {
        fontSize: "14px",
        fontWeight: 500,
        color: "#3a3a3c",
        marginBottom: "8px",
    },
    debugDetails: {
        fontSize: "12px",
        color: "#3a3a3c",
        whiteSpace: "pre-wrap" as const,
        wordBreak: "break-word" as const,
    },
    buttonGroup: {
        display: "flex",
        justifyContent: "center",
        gap: "12px",
        marginTop: "24px",
    },
    button: {
        backgroundColor: "#e0e0e0",
        color: "#1c1c1e",
        padding: "10px 20px",
        fontSize: "14px",
        borderRadius: "8px",
        border: "none",
        cursor: "pointer",
        transition: "background-color 0.2s",
    },
    buttonPrimary: {
        backgroundColor: "#007aff",
        color: "#ffffff",
        padding: "10px 20px",
        fontSize: "14px",
        borderRadius: "8px",
        border: "none",
        cursor: "pointer",
        transition: "background-color 0.2s",
    },
    buttonSecondary: {
        backgroundColor: "#ff3b30",
        color: "#ffffff",
        padding: "10px 20px",
        fontSize: "14px",
        borderRadius: "8px",
        border: "none",
        cursor: "pointer",
        transition: "background-color 0.2s",
    },
};

export default ApplicationErrorBoundary;
