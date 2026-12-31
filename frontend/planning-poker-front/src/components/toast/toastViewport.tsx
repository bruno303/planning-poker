'use client'

import { useToast } from '@/context/toast/toastContext';
import ToastNotifications from './toastNotifications';

export default function ToastViewport() {
  const { toasts, dismiss } = useToast();

  return <ToastNotifications toasts={toasts} onDismiss={dismiss} />;
}
