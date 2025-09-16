import React, { useEffect, useCallback } from "react";

interface Error {
    type: "fetch_failed" | "component_failed" | "render_failed" | "navigation_failed" | "unknown";
    message: string;
    details?: string;
    stack?: string;
    url?: string;
    timestamp: Date;
}

interface ErrorModalProps {
    error: Error | null;
    isOpen: boolean;
    onClose: () => void;
    onRetry?: () => void;
    isDevelopment?: boolean;
}

const ErrorModal = ({ error, isOpen, onClose, onRetry, isDevelopment = false }: ErrorModalProps) => {
    useEffect(() => {
        document.body.style.overflow = isOpen ? "hidden" : "unset";
        return () => { document.body.style.overflow = "unset"; };
    }, [isOpen]);

    const getErrorTitle = (type: Error["type"]): string => {
        switch (type) {
            case "fetch_failed":
                return "Failed to Fetch Page Data";
            case "component_failed":
                return "Failed to Load Page Component";
            case "render_failed":
                return "Page Rendering Error";
            case "navigation_failed":
                return "Navigation Error";
            default:
                return "Unexpected Error";
        }
    };

    const getErrorIcon = (type: Error["type"]): string => {
        switch (type) {
            case "fetch_failed":
                return "⚠";
            case "component_failed":
                return "⚠";
            case "render_failed":
                return "⚠";
            case "navigation_failed":
                return "⚠";
            default:
                return "⚠";
        }
    };

    const getErrorDescription = (type: Error["type"]): string => {
        switch (type) {
            case "fetch_failed":
                return "Momentum was unable to fetch the requested page data from the server.";
            case "component_failed":
                return "Momentum could not load or instantiate the required page component.";
            case "render_failed":
                return "An error occurred while rendering the page component.";
            case "navigation_failed":
                return "Momentum encountered an error during page navigation.";
            default:
                return "An unexpected error occurred in the Momentum framework.";
        }
    };

    if (!isOpen || !error) {
        return null;
    }

    const modalStyles: React.CSSProperties = {
        position: "fixed",
        top: 0,
        left: 0,
        right: 0,
        bottom: 0,
        backgroundColor: "rgba(0, 0, 0, 0.8)",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        zIndex: 9999,
        padding: "20px",
        fontFamily: '-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif',
        backdropFilter: "blur(4px)",
    };

    const contentStyles: React.CSSProperties = {
        backgroundColor: "#1a1a1a",
        border: "1px solid #333",
        borderRadius: "8px",
        boxShadow: "0 25px 50px -12px rgba(0, 0, 0, 0.5)",
        maxWidth: "800px",
        width: "100%",
        maxHeight: "90vh",
        overflow: "hidden",
        position: "relative",
        color: "#d4d4d4",
    };

    const headerStyles: React.CSSProperties = {
        padding: "20px 24px 16px 24px",
        borderBottom: "1px solid #333",
        display: "flex",
        alignItems: "flex-start",
        gap: "16px",
        backgroundColor: "#1e1e1e",
    };

    const iconContainerStyles: React.CSSProperties = {
        width: "40px",
        height: "40px",
        borderRadius: "8px",
        backgroundColor: "#dc2626",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        flexShrink: 0,
        fontSize: "20px",
    };

    const titleStyles: React.CSSProperties = {
        fontSize: "18px",
        fontWeight: "600",
        color: "#ffffff",
        margin: 0,
        lineHeight: "1.4",
    };

    const descriptionStyles: React.CSSProperties = {
        fontSize: "14px",
        color: "#a3a3a3",
        margin: "6px 0 0 0",
        lineHeight: "1.5",
    };

    const closeButtonStyles: React.CSSProperties = {
        position: "absolute",
        top: "16px",
        right: "16px",
        background: "none",
        border: "none",
        fontSize: "20px",
        cursor: "pointer",
        color: "#a3a3a3",
        padding: "8px",
        borderRadius: "6px",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        width: "32px",
        height: "32px",
        transition: "all 0.2s ease",
    };

    const bodyStyles: React.CSSProperties = {
        padding: "0 24px 24px 24px",
        maxHeight: "500px",
        overflowY: "auto",
        backgroundColor: "#1a1a1a",
    };

    const messageStyles: React.CSSProperties = {
        backgroundColor: "#2d1b1b",
        border: "1px solid #dc2626",
        borderRadius: "6px",
        padding: "16px",
        marginBottom: "20px",
        borderLeft: "4px solid #dc2626",
    };

    const messageTextStyles: React.CSSProperties = {
        color: "#fca5a5",
        fontSize: "14px",
        fontWeight: "500",
        margin: 0,
        lineHeight: "1.5",
    };

    const detailsStyles: React.CSSProperties = {
        marginBottom: "20px",
    };

    const detailsLabelStyles: React.CSSProperties = {
        fontSize: "12px",
        fontWeight: "600",
        color: "#fbbf24",
        textTransform: "uppercase" as const,
        letterSpacing: "0.1em",
        marginBottom: "8px",
        display: "flex",
        alignItems: "center",
        gap: "8px",
    };

    const detailsContentStyles: React.CSSProperties = {
        backgroundColor: "#262626",
        border: "1px solid #404040",
        borderRadius: "6px",
        padding: "16px",
        fontSize: "13px",
        fontFamily: '"Fira Code", "JetBrains Mono", Monaco, Menlo, "Ubuntu Mono", monospace',
        color: "#e5e5e5",
        whiteSpace: "pre-wrap" as const,
        wordBreak: "break-word" as const,
        maxHeight: "300px",
        overflowY: "auto",
        lineHeight: "1.6",
    };

    const footerStyles: React.CSSProperties = {
        padding: "16px 24px",
        borderTop: "1px solid #333",
        display: "flex",
        justifyContent: "flex-end",
        gap: "12px",
        backgroundColor: "#1e1e1e",
    };

    const buttonStyles: React.CSSProperties = {
        padding: "10px 20px",
        borderRadius: "6px",
        fontSize: "14px",
        fontWeight: "500",
        cursor: "pointer",
        border: "1px solid transparent",
        transition: "all 0.2s ease",
        fontFamily: "inherit",
    };

    const primaryButtonStyles: React.CSSProperties = {
        ...buttonStyles,
        backgroundColor: "#dc2626",
        color: "#ffffff",
        border: "1px solid #dc2626",
    };

    const secondaryButtonStyles: React.CSSProperties = {
        ...buttonStyles,
        backgroundColor: "transparent",
        color: "#d4d4d4",
        border: "1px solid #525252",
    };

    const timestampStyles: React.CSSProperties = {
        fontSize: "12px",
        color: "#737373",
        marginTop: "16px",
        padding: "12px 16px",
        backgroundColor: "#262626",
        borderRadius: "6px",
        border: "1px solid #404040",
    };

    return (
        <div style={modalStyles} role="dialog" aria-modal="true" aria-labelledby="error-title">
            <div style={contentStyles} onClick={(e) => e.stopPropagation()}>
                <button
                    style={closeButtonStyles}
                    onClick={onClose}
                    aria-label="Close error modal"
                    onMouseEnter={(e) => {
                        e.currentTarget.style.backgroundColor = "#333";
                        e.currentTarget.style.color = "#ffffff";
                    }}
                    onMouseLeave={(e) => {
                        e.currentTarget.style.backgroundColor = "transparent";
                        e.currentTarget.style.color = "#a3a3a3";
                    }}
                >
                    ×
                </button>

                <div style={headerStyles}>
                    <div style={iconContainerStyles}>
                        <span>{getErrorIcon(error.type)}</span>
                    </div>
                    <div style={{ flex: 1 }}>
                        <h2 id="error-title" style={titleStyles}>
                            {getErrorTitle(error.type)}
                        </h2>
                        <p style={descriptionStyles}>{getErrorDescription(error.type)}</p>
                    </div>
                </div>

                <div style={bodyStyles}>
                    <div style={messageStyles}>
                        <p style={messageTextStyles}>{error.message}</p>
                    </div>

                    {error.url && (
                        <div style={detailsStyles}>
                            <div style={detailsLabelStyles}>
                                <span>•</span> URL
                            </div>
                            <div style={detailsContentStyles}>{error.url}</div>
                        </div>
                    )}

                    {error.details && (
                        <div style={detailsStyles}>
                            <div style={detailsLabelStyles}>
                                <span>•</span> Details
                            </div>
                            <div style={detailsContentStyles}>{error.details}</div>
                        </div>
                    )}

                    {isDevelopment && error.stack && (
                        <div style={detailsStyles}>
                            <div style={detailsLabelStyles}>
                                <span>•</span> Stack Trace
                            </div>
                            <div style={detailsContentStyles}>{error.stack}</div>
                        </div>
                    )}

                    <div style={timestampStyles}>
                        <strong>Timestamp:</strong> {error.timestamp.toLocaleString()}
                    </div>
                </div>

                <div style={footerStyles}>
                    {onRetry && (
                        <button
                            style={primaryButtonStyles}
                            onClick={onRetry}
                            onMouseEnter={(e) => {
                                e.currentTarget.style.backgroundColor = "#b91c1c";
                                e.currentTarget.style.transform = "translateY(-1px)";
                            }}
                            onMouseLeave={(e) => {
                                e.currentTarget.style.backgroundColor = "#dc2626";
                                e.currentTarget.style.transform = "translateY(0)";
                            }}
                        >
                            Retry
                        </button>
                    )}
                    <button
                        style={secondaryButtonStyles}
                        onClick={onClose}
                        onMouseEnter={(e) => {
                            e.currentTarget.style.backgroundColor = "#333";
                            e.currentTarget.style.borderColor = "#666";
                        }}
                        onMouseLeave={(e) => {
                            e.currentTarget.style.backgroundColor = "transparent";
                            e.currentTarget.style.borderColor = "#525252";
                        }}
                    >
                        Close
                    </button>
                </div>
            </div>
        </div>
    );
};

export default ErrorModal;