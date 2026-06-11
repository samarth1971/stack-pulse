import "./globals.css";

export const metadata = {
  title: "StackPulse Dashboard",
  description: "Real-time Ephemeral Tech Stack Health Dashboard",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}