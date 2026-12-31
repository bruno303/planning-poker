export type ToastVariant = 'error' | 'success';

export type Toast = {
  id: string;
  message: string;
  variant: ToastVariant;
};
