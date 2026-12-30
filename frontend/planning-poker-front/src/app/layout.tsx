import { LoggerProvider } from "@/context/logger/loggerContext";
import ToastViewport from "@/components/toast/toastViewport";
import { RoomProvider } from "@/context/room/roomContext";
import { ToastProvider } from "@/context/toast/toastContext";
import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import "./globals.css";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "Planning Poker",
  description: "Collaborate and estimate together",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body className={`${geistSans.variable} ${geistMono.variable}`}>
        <RoomProvider>
          <ToastProvider>
            <LoggerProvider>
              {children}
            </LoggerProvider>
            <ToastViewport />
          </ToastProvider>
        </RoomProvider>
      </body>
    </html>
  );
}
