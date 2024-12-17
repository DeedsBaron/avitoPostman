import { useDialog } from "naive-ui";
import { onMounted, onUnmounted } from "vue";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";

const dialogStack: { onPositiveClick: () => void; closeDialog: () => void }[] = [];

const useGlobalDialogHandler = () => {
    const handleKeydown = (e: KeyboardEvent) => {
        const favServiceStore = useFavouriteServiceStore();

        if (!favServiceStore.isMouseInTree) {
            return
        }

        if (e.key === "Enter") {
            console.log("Current dialog stack before Enter:", dialogStack);
            e.preventDefault();

            if (dialogStack.length > 0) {
                const latestDialog = dialogStack[dialogStack.length - 1];

                if (latestDialog.onPositiveClick) {
                    latestDialog.onPositiveClick();
                }

                if (latestDialog.closeDialog) {
                    latestDialog.closeDialog();
                }

                // Clean up the dialog stack to avoid stale references
                dialogStack.pop();
                console.log("Current dialog stack after Enter:", dialogStack);
            }
        } else if (e.key === "Escape") {
            if (dialogStack.length > 0) {
                const latestDialog = dialogStack[dialogStack.length - 1];
                latestDialog.closeDialog();
            }
        }
    };

    onMounted(() => {
        document.addEventListener("keydown", handleKeydown);
    });

    onUnmounted(() => {
        document.removeEventListener("keydown", handleKeydown);
    });
};

// Hook for showing any type of dialog
export default function dialogWrap() {
    const dialog = useDialog();
    useGlobalDialogHandler();

    return ({
                type = "info", // Default to "info" type
                title,
                content,
                positiveText = "OK",
                negativeText = "Cancel",
                onPositiveClick,
                onNegativeClick,
                onAfterEnter,
            }: {
        type?: "info" | "warning" | "success" | "error";
        title: string;
        content: any;
        positiveText?: string;
        negativeText?: string;
        onPositiveClick: () => void;
        onNegativeClick?: () => void;
        onAfterEnter?: () => void;
    }) => {
        const closeDialog = () => {
            if (dialogStack.length > 0) {
                dialogStack.pop();

            }
            dialog.destroyAll();
            console.log('close dialog stack', dialogStack)
        };

        // Dynamically call the dialog method based on "type"
        (dialog[type] as Function)({
            title,
            content,
            positiveText,
            negativeText,
            onPositiveClick: () => {
                onPositiveClick();
                closeDialog();
            },
            onNegativeClick: () => {
                onNegativeClick?.();
                closeDialog();
            },
            onClose: closeDialog,
            onAfterEnter: () => {
                onAfterEnter?.();
            }
        });

        // Push to the dialog stack
        dialogStack.push({ onPositiveClick, closeDialog });
        console.log("Dialog stack after showing dialog:", dialogStack);
    };
}