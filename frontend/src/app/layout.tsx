import type { Metadata } from "next";
import Link from 'next/link';
import "./globals.css";

export const metadata: Metadata = {
  title: "প্রথম আলো | সর্বশেষ বাংলা খবর",
  description: "Clone of the newspaper",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="bn">
      <head>
        <link rel="icon" href="data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 100 100'><text y='.9em' font-size='90'>📰</text></svg>" />
      </head>
      <body>
        
        {/* Top Utility Bar */}
        <div className="top-bar">
          <div className="container">
            <div className="top-bar-left">
              <span>শনিবার, ০৮ আগস্ট ২০২৬</span>
              <span>|</span>
              <span>ঢাকা</span>
            </div>
            <div className="top-bar-right">
              <button className="top-bar-btn">English</button>
              <button className="top-bar-btn">লগইন</button>
            </div>
          </div>
        </div>

        {/* Masthead */}
        <header className="masthead container">
          <Link href="/" className="logo">
            <span className="logo-red">প্রথম</span> আলো
          </Link>
          <div className="header-ad">
            Advertisement (728x90)
          </div>
        </header>

        {/* Main Navigation */}
        <nav className="main-nav">
          <div className="container">
            <Link href="/" className="nav-link">সর্বশেষ</Link>
            <Link href="/" className="nav-link">বিশেষ সংবাদ</Link>
            <Link href="/" className="nav-link">রাজনীতি</Link>
            <Link href="/" className="nav-link">বাংলাদেশ</Link>
            <Link href="/" className="nav-link">বিশ্ব</Link>
            <Link href="/" className="nav-link">বাণিজ্য</Link>
            <Link href="/" className="nav-link">মতামত</Link>
            <Link href="/" className="nav-link">খেলা</Link>
            <Link href="/" className="nav-link">বিনোদন</Link>
            <Link href="/" className="nav-link">চাকরি</Link>
            <Link href="/" className="nav-link">জীবনযাপন</Link>
          </div>
        </nav>

        {/* Page Content */}
        <main>
          {children}
        </main>

        {/* Footer */}
        <footer className="site-footer">
          <div className="container">
            <div className="footer-grid">
              <div className="footer-col">
                <h4>খবর</h4>
                <ul>
                  <li><Link href="/">বাংলাদেশ</Link></li>
                  <li><Link href="/">বিশ্ব</Link></li>
                  <li><Link href="/">বাণিজ্য</Link></li>
                  <li><Link href="/">মতামত</Link></li>
                  <li><Link href="/">খেলা</Link></li>
                </ul>
              </div>
              <div className="footer-col">
                <h4>ফিচার</h4>
                <ul>
                  <li><Link href="/">বিনোদন</Link></li>
                  <li><Link href="/">লাইফস্টাইল</Link></li>
                  <li><Link href="/">টেক</Link></li>
                  <li><Link href="/">চাকরি</Link></li>
                  <li><Link href="/">শিক্ষা</Link></li>
                </ul>
              </div>
              <div className="footer-col">
                <h4>বিশেষ</h4>
                <ul>
                  <li><Link href="/">ফটো গ্যালারি</Link></li>
                  <li><Link href="/">ভিডিও</Link></li>
                  <li><Link href="/">আর্কাইভ</Link></li>
                  <li><Link href="/">ই-পেপার</Link></li>
                </ul>
              </div>
              <div className="footer-col">
                <h4>আমাদের সম্পর্কে</h4>
                <ul>
                  <li><Link href="/">যোগাযোগ</Link></li>
                  <li><Link href="/">বিজ্ঞাপন</Link></li>
                  <li><Link href="/">শর্তাবলী</Link></li>
                  <li><Link href="/">গোপনীয়তা নীতি</Link></li>
                </ul>
              </div>
            </div>
            <div className="footer-bottom">
              স্বত্ব © ২০২৬ প্রথম আলো ক্লোন. সর্বস্বত্ব সংরক্ষিত.
            </div>
          </div>
        </footer>

      </body>
    </html>
  );
}
