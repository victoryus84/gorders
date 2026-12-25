<!DOCTYPE html>
<html lang="ro">

<head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>ServiDar — Certificat Cadou Universal</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <script src="https://cdnjs.cloudflare.com/ajax/libs/qrcodejs/1.0.0/qrcode.min.js"></script>
    <link rel="preconnect" href="https://fonts.googleapis.com" />
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin />
    <link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700;800&display=swap"
        rel="stylesheet" />
    <style>
        body {
            font-family: 'Inter', sans-serif;
        }

        .card-pattern {
            background-image: radial-gradient(rgba(255, 255, 255, 0.14) 1px, transparent 1px);
            background-size: 18px 18px;
        }

        @keyframes pulseBorder {

            0%,
            100% {
                box-shadow: 0 0 0 0 rgba(245, 158, 11, 0.45);
            }

            50% {
                box-shadow: 0 0 0 8px rgba(245, 158, 11, 0);
            }
        }

        .pending-pulse {
            animation: pulseBorder 2s infinite;
        }
    </style>
</head>

<body class="bg-slate-50 text-slate-900 min-h-screen flex flex-col">

    <!-- TOP NAVBAR -->
    <header class="bg-white/90 backdrop-blur border-b border-slate-200 sticky top-0 z-30">
        <div class="max-w-6xl mx-auto px-4 sm:px-6 h-16 flex items-center justify-between gap-3">
            <a href="/" id="brandHomeLink" class="flex items-center gap-2.5 group">
                <div
                    class="w-9 h-9 rounded-xl bg-emerald-600 text-white flex items-center justify-center font-extrabold text-lg shadow-sm group-hover:bg-emerald-700 transition">
                    S
                </div>
                <div>
                    <span class="font-bold text-lg tracking-tight text-slate-900">ServiDar</span>
                    <span
                        class="hidden sm:inline-block text-xs font-medium text-emerald-700 bg-emerald-50 border border-emerald-200 px-2 py-0.5 rounded-full ml-2"
                        data-i18n="universalBadge">Voucher Universal</span>
                </div>
            </a>

            <div class="flex items-center gap-2 sm:gap-3">
                <!-- View Switcher (Store vs Demo Gift Lookup) -->
                <button id="navStoreBtn" type="button"
                    class="text-xs sm:text-sm font-medium px-3 py-1.5 rounded-lg bg-slate-100 hover:bg-slate-200 text-slate-700 transition"
                    data-i18n="navBuy">
                    Cumpără voucher
                </button>

                <!-- Dev API Inspector Toggle -->
                <button id="toggleDevBtn" type="button" title="API Inspector"
                    class="text-xs font-mono px-2.5 py-1.5 rounded-lg border border-slate-200 text-slate-600 hover:bg-slate-100 transition">
                    API
                </button>

                <!-- Language Switcher RU / RO / EN -->
                <div class="inline-flex rounded-lg border border-slate-200 bg-slate-100 p-0.5" role="group"
                    aria-label="Language switcher">
                    <button type="button" data-lang="ro"
                        class="lang-btn px-2.5 py-1 text-xs font-semibold rounded-md transition">RO</button>
                    <button type="button" data-lang="ru"
                        class="lang-btn px-2.5 py-1 text-xs font-semibold rounded-md transition">RU</button>
                    <button type="button" data-lang="en"
                        class="lang-btn px-2.5 py-1 text-xs font-semibold rounded-md transition">EN</button>
                </div>
            </div>
        </div>
    </header>

    <!-- GLOBAL NOTIFICATION BANNER -->
    <div id="globalAlert" class="hidden max-w-6xl mx-auto w-full px-4 sm:px-6 mt-4">
        <div id="globalAlertBox"
            class="rounded-xl px-4 py-3 text-sm font-medium flex items-center justify-between gap-3 border">
            <span id="globalAlertText"></span>
            <button type="button" onclick="hideAlert()"
                class="text-xs opacity-70 hover:opacity-100 font-bold">✕</button>
        </div>
    </div>

    <!-- MAIN CONTENT -->
    <main class="flex-1 max-w-6xl mx-auto w-full px-4 sm:px-6 py-8">

        <!-- ===================================================================== -->
        <!-- VIEW 1: STOREFRONT & CHECKOUT                                         -->
        <!-- ===================================================================== -->
        <section id="storeView" class="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">

            <!-- Left Column: Configuration Form -->
            <div class="lg:col-span-7 bg-white rounded-2xl border border-slate-200 shadow-sm p-6 sm:p-8">
                <div class="mb-6">
                    <h1 class="text-2xl sm:text-3xl font-extrabold text-slate-900 tracking-tight" data-i18n="heroTitle">
                        Oferă libertatea de a alege
                    </h1>
                    <p class="text-slate-600 mt-1.5 text-sm sm:text-base" data-i18n="heroSubtitle">
                        Un singur certificat cadou valabil în întreaga rețea de parteneri. Livrare instantă cu cod QR și
                        confirmare securizată.
                    </p>
                </div>

                <form id="checkoutForm" class="space-y-6" novalidate>
                    <!-- 1. Amount Selection -->
                    <div>
                        <div class="flex items-center justify-between mb-2">
                            <label class="block text-sm font-semibold text-slate-800" data-i18n="amountLabel">1. Alege
                                valoarea (MDL)</label>
                            <span class="text-xs text-slate-500" data-i18n="amountHint">200 – 10.000 MDL (pas
                                100)</span>
                        </div>

                        <div class="grid grid-cols-3 sm:grid-cols-5 gap-2 mb-3">
                            <button type="button" data-amount="500"
                                class="preset-btn py-2.5 px-3 rounded-xl border text-sm font-bold transition">500</button>
                            <button type="button" data-amount="1000"
                                class="preset-btn py-2.5 px-3 rounded-xl border text-sm font-bold transition">1
                                000</button>
                            <button type="button" data-amount="2000"
                                class="preset-btn py-2.5 px-3 rounded-xl border text-sm font-bold transition">2
                                000</button>
                            <button type="button" data-amount="3000"
                                class="preset-btn py-2.5 px-3 rounded-xl border text-sm font-bold transition">3
                                000</button>
                            <button type="button" data-amount="5000"
                                class="preset-btn py-2.5 px-3 rounded-xl border text-sm font-bold transition">5
                                000</button>
                        </div>

                        <div class="relative">
                            <input id="amountInput" type="number" min="200" max="10000" step="100" value="1000"
                                class="w-full rounded-xl border border-slate-300 px-4 py-2.5 pr-16 text-base font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-emerald-500 focus:border-emerald-500" />
                            <span
                                class="absolute right-4 top-1/2 -translate-y-1/2 text-xs font-bold text-slate-400">MDL</span>
                        </div>

                        <!-- Dynamic Split Eligibility Notice -->
                        <div id="splitRuleBadge"
                            class="mt-2.5 text-xs rounded-lg px-3 py-2 bg-slate-100 text-slate-700 flex items-center gap-2">
                            <span class="w-2 h-2 rounded-full bg-emerald-500 shrink-0"></span>
                            <span id="splitRuleText"></span>
                        </div>
                    </div>

                    <!-- 2. Theme Selection -->
                    <div>
                        <label class="block text-sm font-semibold text-slate-800 mb-2" data-i18n="themeLabel">2. Stilul
                            certificatului</label>
                        <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5" id="themeSelector">
                            <button type="button" data-theme="emerald"
                                class="theme-btn p-2.5 rounded-xl border text-left transition flex items-center gap-2">
                                <span
                                    class="w-5 h-5 rounded-full bg-gradient-to-br from-emerald-500 to-teal-800 shrink-0"></span>
                                <span class="text-xs font-semibold truncate" data-i18n="themeEmerald">Smarald</span>
                            </button>
                            <button type="button" data-theme="gold"
                                class="theme-btn p-2.5 rounded-xl border text-left transition flex items-center gap-2">
                                <span
                                    class="w-5 h-5 rounded-full bg-gradient-to-br from-amber-500 to-yellow-800 shrink-0"></span>
                                <span class="text-xs font-semibold truncate" data-i18n="themeGold">Auriu</span>
                            </button>
                            <button type="button" data-theme="royal"
                                class="theme-btn p-2.5 rounded-xl border text-left transition flex items-center gap-2">
                                <span
                                    class="w-5 h-5 rounded-full bg-gradient-to-br from-indigo-600 to-slate-900 shrink-0"></span>
                                <span class="text-xs font-semibold truncate" data-i18n="themeRoyal">Nocturn</span>
                            </button>
                            <button type="button" data-theme="rose"
                                class="theme-btn p-2.5 rounded-xl border text-left transition flex items-center gap-2">
                                <span
                                    class="w-5 h-5 rounded-full bg-gradient-to-br from-rose-500 to-pink-900 shrink-0"></span>
                                <span class="text-xs font-semibold truncate" data-i18n="themeRose">Festiv</span>
                            </button>
                        </div>
                    </div>

                    <!-- 3. Recipient Personalization -->
                    <div class="border-t border-slate-100 pt-5 space-y-4">
                        <h2 class="text-sm font-semibold text-slate-800" data-i18n="recipientSection">3. Personalizare
                            destinatar</h2>
                        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                            <div>
                                <label class="block text-xs font-medium text-slate-600 mb-1"
                                    data-i18n="recipientNameLabel">Nume destinatar</label>
                                <input id="recipientName" type="text" maxlength="100" placeholder="Elena Popescu"
                                    class="w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-emerald-500" />
                            </div>
                            <div>
                                <label class="block text-xs font-medium text-slate-600 mb-1"
                                    data-i18n="recipientPhoneLabel">Telefon destinatar (opțional / SMS)</label>
                                <input id="recipientPhone" type="tel" maxlength="30" placeholder="+373 69 000 000"
                                    class="w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-emerald-500" />
                            </div>
                        </div>
                        <div>
                            <label class="block text-xs font-medium text-slate-600 mb-1" data-i18n="greetingLabel">Mesaj
                                de felicitare</label>
                            <textarea id="greetingMessage" rows="2" maxlength="300"
                                class="w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-emerald-500"></textarea>
                        </div>
                    </div>

                    <!-- 4. Buyer Details -->
                    <div class="border-t border-slate-100 pt-5 space-y-4">
                        <h2 class="text-sm font-semibold text-slate-800" data-i18n="buyerSection">4. Datele
                            cumpărătorului</h2>
                        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3.5">
                            <div>
                                <label class="block text-xs font-medium text-slate-600 mb-1"><span
                                        data-i18n="buyerNameLabel">Numele tău</span> *</label>
                                <input id="buyerName" type="text" required maxlength="100" placeholder="Ion Rusu"
                                    class="w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-emerald-500" />
                            </div>
                            <div>
                                <label class="block text-xs font-medium text-slate-600 mb-1"><span
                                        data-i18n="buyerEmailLabel">Email</span> *</label>
                                <input id="buyerEmail" type="email" required maxlength="120"
                                    placeholder="ion@example.md"
                                    class="w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-emerald-500" />
                            </div>
                            <div>
                                <label class="block text-xs font-medium text-slate-600 mb-1"><span
                                        data-i18n="buyerPhoneLabel">Telefon</span> *</label>
                                <input id="buyerPhone" type="tel" required maxlength="30" placeholder="+373 60 123 456"
                                    class="w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-emerald-500" />
                            </div>
                        </div>

                        <label class="flex items-start gap-2.5 cursor-pointer pt-1">
                            <input id="protectWithPin" type="checkbox"
                                class="mt-0.5 rounded border-slate-300 text-emerald-600 focus:ring-emerald-500" />
                            <span class="text-xs text-slate-600" data-i18n="protectPinLabel">
                                Generează cod suplimentar de protecție (4 cifre) pentru linkul cadoului
                            </span>
                        </label>
                    </div>

                    <!-- Submit CTA -->
                    <button id="checkoutSubmitBtn" type="submit"
                        class="w-full py-3.5 px-6 rounded-xl bg-emerald-600 hover:bg-emerald-700 active:scale-[0.99] text-white font-bold text-base shadow-md shadow-emerald-600/20 transition flex items-center justify-center gap-2">
                        <span data-i18n="checkoutBtn">Creează voucherul și treci la plată</span>
                        <span>→</span>
                    </button>
                </form>
            </div>

            <!-- Right Column: Live Preview & Payment Simulation Modal/Card -->
            <div class="lg:col-span-5 space-y-6 lg:sticky lg:top-24">
                <!-- Live Certificate Card -->
                <div id="previewCard"
                    class="rounded-2xl p-6 sm:p-7 text-white shadow-xl card-pattern relative overflow-hidden transition-all duration-300 bg-gradient-to-br from-emerald-600 via-emerald-700 to-teal-900">
                    <div class="flex items-center justify-between mb-6">
                        <div>
                            <p class="text-[11px] uppercase tracking-widest text-white/75 font-semibold"
                                data-i18n="cardHeader">Certificat Cadou Universal</p>
                            <p class="text-lg font-extrabold tracking-tight">ServiDar</p>
                        </div>
                        <div class="px-3 py-1 rounded-full bg-white/15 backdrop-blur text-xs font-semibold">
                            365 <span data-i18n="daysLabel">zile</span>
                        </div>
                    </div>

                    <div class="my-6">
                        <p class="text-xs text-white/75 mb-1" data-i18n="nominalLabel">Valoare nominală</p>
                        <div class="flex items-baseline gap-2">
                            <span id="previewAmount" class="text-4xl sm:text-5xl font-extrabold tracking-tight">1
                                000</span>
                            <span class="text-lg font-bold text-white/90">MDL</span>
                        </div>
                    </div>

                    <div class="bg-black/20 backdrop-blur-sm rounded-xl p-4 space-y-1.5 border border-white/10">
                        <p class="text-xs text-white/70">
                            <span data-i18n="forLabel">Pentru:</span>
                            <strong id="previewRecipient" class="text-white font-semibold ml-1">Elena Popescu</strong>
                        </p>
                        <p id="previewGreeting" class="text-sm text-white/95 italic leading-relaxed">
                            La mulți ani și cumpărături inspirate!
                        </p>
                    </div>

                    <div
                        class="mt-5 pt-4 border-t border-white/15 flex items-center justify-between text-[11px] text-white/75">
                        <span>QR + PIN Security</span>
                        <span>GV-PREVIEW</span>
                    </div>
                </div>

                <!-- Step 2: Pending Payment Activation Box (Shown right after Checkout API returns 201) -->
                <div id="paymentBox"
                    class="hidden bg-white rounded-2xl border-2 border-amber-400 shadow-lg p-6 space-y-4">
                    <div class="flex items-start justify-between gap-2">
                        <div>
                            <span
                                class="inline-block text-[11px] font-bold uppercase tracking-wider px-2.5 py-0.5 rounded-full bg-amber-100 text-amber-800"
                                data-i18n="pendingPaymentBadge">
                                Așteaptă confirmarea plății
                            </span>
                            <h3 class="text-lg font-bold text-slate-900 mt-1.5" data-i18n="paymentBoxTitle">Voucher
                                rezervat cu succes</h3>
                        </div>
                        <span id="createdVoucherCode"
                            class="font-mono text-xs font-bold bg-slate-100 px-2.5 py-1 rounded-lg text-slate-700"></span>
                    </div>

                    <p class="text-sm text-slate-600" data-i18n="paymentBoxDesc">
                        Apasă butonul de mai jos pentru a trimite confirmarea plății către webhook-ul backend-ului și a
                        activa instant voucherul.
                    </p>

                    <div id="linkPasswordAlert"
                        class="hidden rounded-xl bg-indigo-50 border border-indigo-200 p-3 text-xs text-indigo-900">
                        <span class="font-semibold" data-i18n="linkPassSaved">Parolă protecție link (salveaz-o pentru
                            destinatar):</span>
                        <strong id="createdLinkPassword"
                            class="font-mono text-sm ml-1.5 bg-white px-2 py-0.5 rounded border border-indigo-200"></strong>
                    </div>

                    <button id="confirmPaymentBtn" type="button"
                        class="w-full py-3 px-4 rounded-xl bg-amber-500 hover:bg-amber-600 text-slate-950 font-bold text-sm shadow transition flex items-center justify-center gap-2">
                        <span>💳</span>
                        <span data-i18n="confirmPaymentBtn">Confirmă plata și activează voucherul</span>
                    </button>
                </div>

                <!-- Quick Open Existing Token -->
                <div class="bg-white rounded-2xl border border-slate-200 p-4">
                    <label class="block text-xs font-semibold text-slate-600 mb-2" data-i18n="lookupExistingLabel">
                        Ai deja un link sau token de voucher?
                    </label>
                    <div class="flex gap-2">
                        <input id="manualTokenInput" type="text" placeholder="token..."
                            class="flex-1 rounded-xl border border-slate-300 px-3 py-2 text-xs font-mono focus:outline-none focus:ring-2 focus:ring-emerald-500" />
                        <button id="openTokenBtn" type="button"
                            class="px-3.5 py-2 rounded-xl bg-slate-900 hover:bg-slate-800 text-white text-xs font-semibold transition"
                            data-i18n="openBtn">
                            Deschide
                        </button>
                    </div>
                </div>
            </div>
        </section>

        <!-- ===================================================================== -->
        <!-- VIEW 2: RECIPIENT PAGE (/gift/:token) WITH LIVE SPEND CONFIRMATION    -->
        <!-- ===================================================================== -->
        <section id="recipientView" class="hidden max-w-3xl mx-auto space-y-6">

            <!-- Live Pending Spend Confirmation Banner (Appears automatically via polling) -->
            <div id="pendingSpendCard"
                class="hidden bg-amber-50 border-2 border-amber-400 rounded-2xl p-6 shadow-lg pending-pulse space-y-4">
                <div class="flex items-start justify-between gap-3">
                    <div>
                        <span
                            class="inline-flex items-center gap-1.5 text-xs font-bold uppercase tracking-wider px-2.5 py-1 rounded-full bg-amber-200 text-amber-900">
                            <span class="w-2 h-2 rounded-full bg-amber-600 animate-ping"></span>
                            <span data-i18n="spendRequestBadge">Solicitare de retragere la casă</span>
                        </span>
                        <h2 class="text-xl font-extrabold text-slate-900 mt-2" data-i18n="spendRequestTitle">
                            Confirmă utilizarea voucherului
                        </h2>
                    </div>
                    <div class="text-right">
                        <span class="text-[11px] text-slate-500 block" data-i18n="expiresInLabel">Expiră în</span>
                        <span id="pendingCountdown"
                            class="font-mono text-base font-extrabold text-amber-800">05:00</span>
                    </div>
                </div>

                <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 bg-white rounded-xl p-4 border border-amber-200">
                    <div>
                        <span class="text-xs text-slate-500 block" data-i18n="partnerLabel">Partener</span>
                        <strong id="pendingPartnerName" class="text-sm font-bold text-slate-900">—</strong>
                    </div>
                    <div>
                        <span class="text-xs text-slate-500 block" data-i18n="spendAmountLabel">Sumă solicitată</span>
                        <strong id="pendingAmount" class="text-base font-extrabold text-rose-600">0 MDL</strong>
                    </div>
                    <div>
                        <span class="text-xs text-slate-500 block" data-i18n="balanceAfterLabel">Sold rămas după</span>
                        <strong id="pendingBalanceAfter" class="text-sm font-bold text-emerald-700">0 MDL</strong>
                    </div>
                </div>

                <!-- Optional SMS Code field if ConfirmationMethod == sms_code -->
                <div id="smsCodeWrapper" class="hidden">
                    <label class="block text-xs font-semibold text-slate-700 mb-1" data-i18n="smsCodeLabel">
                        Introdu codul de confirmare primit prin SMS
                    </label>
                    <input id="smsCodeInput" type="text" maxlength="6" placeholder="1234"
                        class="w-full sm:w-48 rounded-xl border border-slate-300 bg-white px-3.5 py-2 font-mono text-base font-bold tracking-widest focus:outline-none focus:ring-2 focus:ring-amber-500" />
                </div>

                <div class="flex flex-col sm:flex-row gap-3">
                    <button id="confirmSpendBtn" type="button"
                        class="flex-1 py-3 px-5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-sm shadow transition flex items-center justify-center gap-2">
                        <span>✓</span>
                        <span data-i18n="confirmSpendBtn">Confirmă retragerea</span>
                    </button>
                    <button id="refreshVoucherBtn" type="button"
                        class="py-3 px-4 rounded-xl bg-white hover:bg-slate-100 border border-slate-300 text-slate-700 font-semibold text-sm transition"
                        data-i18n="refreshBtn">
                        Actualizează
                    </button>
                </div>
            </div>

            <!-- Main Recipient Voucher Card -->
            <div class="bg-white rounded-2xl border border-slate-200 shadow-sm overflow-hidden">
                <!-- Colored Header (updated dynamically by resolveVoucherTheme) -->
                <div id="giftHeaderBanner"
                    class="p-6 sm:p-8 text-white relative overflow-hidden transition-all duration-300 card-pattern bg-gradient-to-br from-emerald-600 via-emerald-700 to-teal-900">
                    <div class="flex flex-wrap items-center justify-between gap-2 mb-6">
                        <div>
                            <p class="text-xs uppercase tracking-widest text-white/75 font-semibold">ServiDar</p>
                            <h1 class="text-2xl font-extrabold mt-0.5">
                                <span data-i18n="giftForTitle">Cadou pentru</span>
                                <span id="giftRecipientName">—</span>
                            </h1>
                        </div>
                        <span id="giftStatusBadge"
                            class="px-3 py-1 rounded-full text-xs font-bold uppercase tracking-wider bg-white/20 backdrop-blur">
                            ACTIVE
                        </span>
                    </div>

                    <p id="giftGreetingMessage"
                        class="text-sm sm:text-base text-white/95 italic bg-black/20 rounded-xl p-4 border border-white/10 mb-6">
                    </p>

                    <div class="grid grid-cols-2 sm:grid-cols-3 gap-4 pt-2">
                        <div>
                            <span class="text-xs text-white/75 block" data-i18n="availableBalanceLabel">Sold
                                disponibil</span>
                            <span id="giftRemainingBalance" class="text-2xl sm:text-3xl font-extrabold">0 MDL</span>
                        </div>
                        <div>
                            <span class="text-xs text-white/75 block" data-i18n="initialNominalLabel">Nominal
                                inițial</span>
                            <span id="giftInitialAmount" class="text-lg font-bold text-white/90">0 MDL</span>
                        </div>
                        <div class="col-span-2 sm:col-span-1">
                            <span class="text-xs text-white/75 block" data-i18n="validUntilLabel">Valabil până la</span>
                            <span id="giftExpiresAt" class="text-sm font-semibold text-white/95">—</span>
                        </div>
                    </div>
                </div>

                <!-- QR Code, PIN & Split Rules -->
                <div class="p-6 sm:p-8 grid grid-cols-1 md:grid-cols-12 gap-6 items-center">
                    <div
                        class="md:col-span-5 flex flex-col items-center justify-center bg-slate-50 rounded-2xl p-5 border border-slate-200">
                        <div id="qrcodeContainer" class="bg-white p-3 rounded-xl shadow-sm border border-slate-100">
                        </div>
                        <p id="giftCodeText"
                            class="font-mono text-sm font-extrabold text-slate-900 mt-3 tracking-wider">GV-00000000</p>
                        <p class="text-[11px] text-slate-500 mt-0.5" data-i18n="scanHint">Prezintă codul QR la casă</p>
                    </div>

                    <div class="md:col-span-7 space-y-4">
                        <div
                            class="rounded-xl bg-slate-50 border border-slate-200 p-4 flex items-center justify-between">
                            <div>
                                <span class="text-xs text-slate-500 block" data-i18n="manualPinLabel">PIN pentru
                                    introducere manuală</span>
                                <strong id="giftPinCode"
                                    class="font-mono text-2xl font-extrabold tracking-[0.2em] text-slate-900">000000</strong>
                            </div>
                            <button id="copyPinBtn" type="button"
                                class="px-3 py-1.5 rounded-lg bg-white border border-slate-300 hover:bg-slate-100 text-xs font-semibold text-slate-700 transition"
                                data-i18n="copyBtn">
                                Copiază
                            </button>
                        </div>

                        <div id="giftSplitInfo"
                            class="rounded-xl bg-emerald-50 border border-emerald-200 p-3.5 text-xs text-emerald-900 leading-relaxed">
                        </div>

                        <!-- Live Sync Status Indicator -->
                        <div class="flex items-center justify-between text-xs text-slate-500 pt-1">
                            <span class="inline-flex items-center gap-1.5">
                                <span class="w-2 h-2 rounded-full bg-emerald-500 animate-pulse"></span>
                                <span data-i18n="liveSyncText">Sincronizare live activă pentru confirmări la casă</span>
                            </span>
                            <button type="button" onclick="loadVoucherByToken(state.activeToken, true)"
                                class="text-emerald-700 font-semibold hover:underline" data-i18n="syncNowBtn">
                                Verifică acum
                            </button>
                        </div>
                    </div>
                </div>

                <!-- Download PNG & Social Share Actions -->
                <div class="px-6 sm:px-8 py-5 bg-slate-50 border-t border-slate-200 space-y-3">
                    <div class="flex flex-wrap gap-2.5">
                        <button id="downloadPngBtn" type="button"
                            class="px-4 py-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 text-white text-xs sm:text-sm font-bold transition flex items-center gap-2">
                            <span>⬇</span>
                            <span data-i18n="downloadPngBtn">Descarcă PNG cu QR</span>
                        </button>

                        <button id="copyLinkBtn" type="button"
                            class="px-4 py-2.5 rounded-xl bg-white hover:bg-slate-100 border border-slate-300 text-slate-800 text-xs sm:text-sm font-semibold transition"
                            data-i18n="copyLinkBtn">
                            Copiază linkul
                        </button>

                        <a id="shareWhatsapp" target="_blank" rel="noopener"
                            class="px-3.5 py-2.5 rounded-xl bg-[#25D366] hover:opacity-95 text-white text-xs sm:text-sm font-bold transition">
                            WhatsApp
                        </a>
                        <a id="shareTelegram" target="_blank" rel="noopener"
                            class="px-3.5 py-2.5 rounded-xl bg-[#229ED9] hover:opacity-95 text-white text-xs sm:text-sm font-bold transition">
                            Telegram
                        </a>
                        <a id="shareViber" target="_blank" rel="noopener"
                            class="px-3.5 py-2.5 rounded-xl bg-[#7360F2] hover:opacity-95 text-white text-xs sm:text-sm font-bold transition">
                            Viber
                        </a>
                    </div>
                </div>
            </div>

            <!-- Transaction History -->
            <div class="bg-white rounded-2xl border border-slate-200 shadow-sm p-6">
                <h3 class="text-base font-bold text-slate-900 mb-4" data-i18n="historyTitle">Istoric utilizări</h3>
                <div id="historyList" class="space-y-2.5"></div>
            </div>
        </section>

        <!-- ===================================================================== -->
        <!-- DEV / API PAYLOAD INSPECTOR DRAWER                                    -->
        <!-- ===================================================================== -->
        <section id="devDrawer"
            class="hidden mt-8 bg-slate-900 text-slate-100 rounded-2xl p-6 border border-slate-800 shadow-xl">
            <div class="flex items-center justify-between mb-3">
                <div class="flex items-center gap-2">
                    <span class="w-2.5 h-2.5 rounded-full bg-emerald-400"></span>
                    <h3 class="font-mono text-xs sm:text-sm font-bold uppercase tracking-wider text-emerald-400">
                        API Inspector (/api/v1/public/vouchers)
                    </h3>
                </div>
                <span id="devEndpointLabel" class="font-mono text-xs text-slate-400">POST
                    /api/v1/public/vouchers/checkout</span>
            </div>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                    <p class="text-[11px] font-mono text-slate-400 mb-1">LAST REQUEST PAYLOAD:</p>
                    <pre id="devRequestJson"
                        class="bg-slate-950 rounded-xl p-3.5 text-xs font-mono text-emerald-300 overflow-x-auto max-h-60"></pre>
                </div>
                <div>
                    <p class="text-[11px] font-mono text-slate-400 mb-1">LAST SERVER RESPONSE:</p>
                    <pre id="devResponseJson"
                        class="bg-slate-950 rounded-xl p-3.5 text-xs font-mono text-amber-300 overflow-x-auto max-h-60">// Waiting for API call...</pre>
                </div>
            </div>
        </section>

    </main>

    <!-- Hidden Canvas for High-Res Certificate PNG Export -->
    <canvas id="exportCanvas" width="1080" height="620" class="hidden"></canvas>

    <script>
        const API_BASE = '/api/v1/public/vouchers';

        const THEMES = {
            emerald: { from: '#059669', to: '#064e3b', classes: 'from-emerald-600 via-emerald-700 to-teal-900' },
            gold: { from: '#d97706', to: '#78350f', classes: 'from-amber-500 via-amber-700 to-yellow-950' },
            royal: { from: '#4f46e5', to: '#0f172a', classes: 'from-indigo-600 via-indigo-900 to-slate-950' },
            rose: { from: '#e11d48', to: '#881337', classes: 'from-rose-500 via-rose-700 to-pink-950' }
        };

         // Mapare fallback după theme_id din tabela voucher_themes
        const THEME_ID_MAP = {
            1: 'emerald',
            2: 'gold',
            3: 'rose',
            4: 'royal'
        };

        const I18N = {
            ro: {
                universalBadge: 'Voucher Universal',
                navBuy: 'Cumpără voucher',
                heroTitle: 'Oferă libertatea de a alege',
                heroSubtitle: 'Un singur certificat cadou valabil în întreaga rețea de parteneri. Livrare instantă cu cod QR și confirmare securizată.',
                amountLabel: '1. Alege valoarea (MDL)',
                amountHint: '200 – 10.000 MDL (pas 100)',
                splitAllowed: 'Eligibil pentru fracționare: destinatarul poate cheltui în mai multe vizite (minim 1.000 MDL per retragere).',
                splitSingle: 'Utilizare integrală într-o singură vizită (fracționarea este disponibilă de la 2.000 MDL).',
                themeLabel: '2. Stilul certificatului',
                themeEmerald: 'Smarald',
                themeGold: 'Auriu',
                themeRoyal: 'Nocturn',
                themeRose: 'Festiv',
                recipientSection: '3. Personalizare destinatar',
                recipientNameLabel: 'Nume destinatar',
                recipientPhoneLabel: 'Telefon destinatar (opțional / SMS)',
                greetingLabel: 'Mesaj de felicitare',
                defaultGreeting: 'La mulți ani și cumpărături inspirate!',
                buyerSection: '4. Datele cumpărătorului',
                buyerNameLabel: 'Numele tău',
                buyerEmailLabel: 'Email',
                buyerPhoneLabel: 'Telefon',
                protectPinLabel: 'Generează cod suplimentar de protecție (4 cifre) pentru linkul cadoului',
                checkoutBtn: 'Creează voucherul și treci la plată',
                cardHeader: 'Certificat Cadou Universal',
                daysLabel: 'zile',
                nominalLabel: 'Valoare nominală',
                forLabel: 'Pentru:',
                pendingPaymentBadge: 'Așteaptă confirmarea plății',
                paymentBoxTitle: 'Voucher rezervat cu succes',
                paymentBoxDesc: 'Apasă butonul de mai jos pentru a trimite confirmarea plății către backend și a activa instant voucherul.',
                linkPassSaved: 'Parolă protecție link (salveaz-o pentru destinatar):',
                confirmPaymentBtn: 'Confirmă plata și activează voucherul',
                lookupExistingLabel: 'Ai deja un link sau token de voucher?',
                openBtn: 'Deschide',
                spendRequestBadge: 'Solicitare de retragere la casă',
                spendRequestTitle: 'Confirmă utilizarea voucherului',
                expiresInLabel: 'Expiră în',
                partnerLabel: 'Partener',
                spendAmountLabel: 'Sumă solicitată',
                balanceAfterLabel: 'Sold rămas după',
                smsCodeLabel: 'Introdu codul de confirmare primit prin SMS',
                confirmSpendBtn: 'Confirmă retragerea',
                refreshBtn: 'Actualizează',
                giftForTitle: 'Cadou pentru',
                availableBalanceLabel: 'Sold disponibil',
                initialNominalLabel: 'Nominal inițial',
                validUntilLabel: 'Valabil până la',
                scanHint: 'Prezintă codul QR la casă',
                manualPinLabel: 'PIN pentru introducere manuală',
                copyBtn: 'Copiază',
                copiedToast: 'Copiat în clipboard!',
                downloadPngBtn: 'Descarcă PNG cu QR',
                copyLinkBtn: 'Copiază linkul',
                liveSyncText: 'Sincronizare live activă pentru confirmări la casă',
                syncNowBtn: 'Verifică acum',
                historyTitle: 'Istoric utilizări',
                noHistory: 'Încă nu există retrageri efectuate pe acest voucher.',
                errAmountRange: 'Suma trebuie să fie între 200 și 10.000 MDL, multiplu de 100.',
                errBuyerRequired: 'Completează numele, emailul și telefonul cumpărătorului.',
                msgActivated: 'Voucherul a fost activat cu succes!',
                msgSpendConfirmed: 'Retragerea a fost confirmată! Sold actualizat.',
                shareText: 'Ți-am trimis un certificat cadou ServiDar! Deschide linkul pentru codul QR:',
                statusMap: {
                    pending_payment: 'Așteaptă plata',
                    active: 'Activ',
                    partially_used: 'Parțial utilizat',
                    depleted: 'Epuizat',
                    expired: 'Expirat',
                    blocked: 'Blocat',
                    refunded: 'Returnat'
                }
            },
            ru: {
                universalBadge: 'Универсальный ваучер',
                navBuy: 'Купить ваучер',
                heroTitle: 'Подарите свободу выбора',
                heroSubtitle: 'Единый подарочный сертификат во всей сети партнёров. Мгновенная доставка с QR-кодом и безопасным подтверждением.',
                amountLabel: '1. Выберите номинал (MDL)',
                amountHint: '200 – 10 000 MDL (шаг 100)',
                splitAllowed: 'Доступно частичное списание: получатель может использовать сумму за несколько визитов (от 1 000 MDL за раз).',
                splitSingle: 'Единоразовое использование всей суммы (дробление доступно от 2 000 MDL).',
                themeLabel: '2. Дизайн сертификата',
                themeEmerald: 'Изумруд',
                themeGold: 'Золото',
                themeRoyal: 'Ночной',
                themeRose: 'Праздничный',
                recipientSection: '3. Данные получателя',
                recipientNameLabel: 'Имя получателя',
                recipientPhoneLabel: 'Телефон получателя (необязательно / SMS)',
                greetingLabel: 'Текст поздравления',
                defaultGreeting: 'С праздником и приятных покупок!',
                buyerSection: '4. Данные покупателя',
                buyerNameLabel: 'Ваше имя',
                buyerEmailLabel: 'Email',
                buyerPhoneLabel: 'Телефон',
                protectPinLabel: 'Сгенерировать дополнительный 4-значный пароль для защиты ссылки',
                checkoutBtn: 'Создать ваучер и перейти к оплате',
                cardHeader: 'Универсальный подарочный сертификат',
                daysLabel: 'дней',
                nominalLabel: 'Номинал',
                forLabel: 'Кому:',
                pendingPaymentBadge: 'Ожидает подтверждения оплаты',
                paymentBoxTitle: 'Ваучер успешно зарезервирован',
                paymentBoxDesc: 'Нажмите кнопку ниже, чтобы отправить подтверждение оплаты на сервер и мгновенно активировать ваучер.',
                linkPassSaved: 'Пароль защиты ссылки (сохраните для получателя):',
                confirmPaymentBtn: 'Подтвердить оплату и активировать',
                lookupExistingLabel: 'Уже есть ссылка или токен ваучера?',
                openBtn: 'Открыть',
                spendRequestBadge: 'Запрос на списание на кассе',
                spendRequestTitle: 'Подтвердите использование ваучера',
                expiresInLabel: 'Истекает через',
                partnerLabel: 'Партнёр',
                spendAmountLabel: 'Сумма списания',
                balanceAfterLabel: 'Остаток после',
                smsCodeLabel: 'Введите код подтверждения из SMS',
                confirmSpendBtn: 'Подтвердить списание',
                refreshBtn: 'Обновить',
                giftForTitle: 'Подарок для',
                availableBalanceLabel: 'Доступный баланс',
                initialNominalLabel: 'Начальный номинал',
                validUntilLabel: 'Действителен до',
                scanHint: 'Покажите QR-код на кассе',
                manualPinLabel: 'PIN для ручного ввода',
                copyBtn: 'Копировать',
                copiedToast: 'Скопировано!',
                downloadPngBtn: 'Скачать PNG с QR',
                copyLinkBtn: 'Копировать ссылку',
                liveSyncText: 'Автообновление активно для подтверждения операций на кассе',
                syncNowBtn: 'Проверить сейчас',
                historyTitle: 'История операций',
                noHistory: 'По этому ваучеру ещё не было списаний.',
                errAmountRange: 'Сумма должна быть от 200 до 10 000 MDL, кратной 100.',
                errBuyerRequired: 'Заполните имя, email и телефон покупателя.',
                msgActivated: 'Ваучер успешно активирован!',
                msgSpendConfirmed: 'Списание подтверждено! Баланс обновлён.',
                shareText: 'Вам отправлен подарочный сертификат ServiDar! Откройте ссылку для QR-кода:',
                statusMap: {
                    pending_payment: 'Ожидает оплаты',
                    active: 'Активен',
                    partially_used: 'Частично использован',
                    depleted: 'Использован',
                    expired: 'Истёк',
                    blocked: 'Заблокирован',
                    refunded: 'Возвращён'
                }
            },
            en: {
                universalBadge: 'Universal Voucher',
                navBuy: 'Buy Voucher',
                heroTitle: 'Give the freedom of choice',
                heroSubtitle: 'One universal gift certificate accepted across our entire partner network. Instant QR delivery and live spend protection.',
                amountLabel: '1. Choose value (MDL)',
                amountHint: '200 – 10,000 MDL (step 100)',
                splitAllowed: 'Splittable balance: recipient can spend across multiple visits (minimum 1,000 MDL per transaction).',
                splitSingle: 'Single full redemption (splitting is enabled starting from 2,000 MDL).',
                themeLabel: '2. Certificate style',
                themeEmerald: 'Emerald',
                themeGold: 'Gold',
                themeRoyal: 'Midnight',
                themeRose: 'Festive',
                recipientSection: '3. Recipient personalization',
                recipientNameLabel: 'Recipient name',
                recipientPhoneLabel: 'Recipient phone (optional / SMS)',
                greetingLabel: 'Greeting message',
                defaultGreeting: 'Warm wishes and happy shopping!',
                buyerSection: '4. Buyer details',
                buyerNameLabel: 'Your name',
                buyerEmailLabel: 'Email',
                buyerPhoneLabel: 'Phone',
                protectPinLabel: 'Generate an extra 4-digit access password for the gift link',
                checkoutBtn: 'Create voucher & proceed to payment',
                cardHeader: 'Universal Gift Certificate',
                daysLabel: 'days',
                nominalLabel: 'Face value',
                forLabel: 'For:',
                pendingPaymentBadge: 'Awaiting payment confirmation',
                paymentBoxTitle: 'Voucher reserved successfully',
                paymentBoxDesc: 'Click below to trigger the payment webhook and activate this voucher immediately.',
                linkPassSaved: 'Link protection password (save for recipient):',
                confirmPaymentBtn: 'Confirm payment & activate voucher',
                lookupExistingLabel: 'Already have a voucher link or token?',
                openBtn: 'Open',
                spendRequestBadge: 'Live POS Spend Request',
                spendRequestTitle: 'Confirm voucher withdrawal',
                expiresInLabel: 'Expires in',
                partnerLabel: 'Partner',
                spendAmountLabel: 'Requested amount',
                balanceAfterLabel: 'Remaining after',
                smsCodeLabel: 'Enter the SMS confirmation code',
                confirmSpendBtn: 'Confirm withdrawal',
                refreshBtn: 'Refresh',
                giftForTitle: 'Gift for',
                availableBalanceLabel: 'Available balance',
                initialNominalLabel: 'Initial amount',
                validUntilLabel: 'Valid until',
                scanHint: 'Show this QR code at checkout',
                manualPinLabel: 'Manual entry PIN',
                copyBtn: 'Copy',
                copiedToast: 'Copied to clipboard!',
                downloadPngBtn: 'Download PNG with QR',
                copyLinkBtn: 'Copy link',
                liveSyncText: 'Live sync active for in-store spend confirmations',
                syncNowBtn: 'Check now',
                historyTitle: 'Redemption history',
                noHistory: 'No redemptions recorded on this voucher yet.',
                errAmountRange: 'Amount must be between 200 and 10,000 MDL in steps of 100.',
                errBuyerRequired: 'Please enter buyer name, email, and phone.',
                msgActivated: 'Voucher activated successfully!',
                msgSpendConfirmed: 'Withdrawal confirmed! Balance updated.',
                shareText: 'I sent you a ServiDar universal gift voucher! Open the link for your QR code:',
                statusMap: {
                    pending_payment: 'Pending Payment',
                    active: 'Active',
                    partially_used: 'Partially Used',
                    depleted: 'Depleted',
                    expired: 'Expired',
                    blocked: 'Blocked',
                    refunded: 'Refunded'
                }
            }
        };

        const state = {
            lang: localStorage.getItem('gorders_voucher_lang') || 'ro',
            amount: 1000,
            themeCode: 'emerald',
            createdVoucher: null,
            activeToken: null,
            activeVoucherData: null,
            pollTimer: null,
            countdownTimer: null
        };

        function t(key) {
            return (I18N[state.lang] && I18N[state.lang][key]) || I18N.ro[key] || key;
        }

        function escapeHtml(str) {
            return String(str ?? '')
                .replace(/&/g, '&amp;')
                .replace(/</g, '&lt;')
                .replace(/>/g, '&gt;')
                .replace(/"/g, '&quot;')
                .replace(/'/g, '&#39;');
        }

        function formatMoney(val, currency = 'MDL') {
            const num = Number(val || 0);
            return `${num.toLocaleString('ro-RO', { maximumFractionDigits: 0 })} ${currency}`;
        }

        function isValidHexColor(val) {
            return typeof val === 'string' && /^#([0-9a-f]{3}|[0-9a-f]{6}|[0-9a-f]{8})$/i.test(val.trim());
        }

        function resolveVoucherTheme(v) {
                const rawCode = String(v?.theme_code || v?.theme?.code || '').trim().toLowerCase();

                // 1. Точные цвета из API (для кастомных тем из БД)
                if (v?.primary_color && v?.secondary_color) {
                    return {
                        code: rawCode || 'custom',
                        from: v.primary_color,
                        to: v.secondary_color,
                        bg: v.image_url || THEMES[rawCode]?.bg || null,
                    };
                }

                // 2. Короткий код темы: emerald / gold / royal / rose
                if (THEMES[rawCode]) {
                    return { code: rawCode, ...THEMES[rawCode] };
                }

                // 3. Fallback по ID (если THEME_ID_MAP есть в файле)
                const idKey = typeof THEME_ID_MAP !== 'undefined' ? THEME_ID_MAP[Number(v?.theme_id)] : null;
                if (idKey && THEMES[idKey]) {
                    return { code: idKey, ...THEMES[idKey] };
                }

                // 4. Fallback на выбранную в форме тему или emerald
                const fallbackKey = THEMES[state.themeCode] ? state.themeCode : 'emerald';
                return { code: fallbackKey, ...THEMES[fallbackKey] };
            }

        function applyCardGradient(el, theme) {
            if (!el || !theme) return;
            el.classList.remove('card-pattern');
            el.style.setProperty('background-color', theme.to, 'important');

            const fallback = `radial-gradient(rgba(255, 255, 255, 0.14) 1px, transparent 1px), linear-gradient(135deg, ${theme.from}, ${theme.to})`;

            if (theme.bg) {
                el.style.setProperty('background-image', `url('${theme.bg}'), ${fallback}`, 'important');
                el.style.setProperty('background-size', 'cover, 18px 18px, 100% 100%', 'important');
                el.style.setProperty('background-position', 'center, 0 0, 0 0', 'important');
                el.style.setProperty('background-repeat', 'no-repeat, repeat, no-repeat', 'important');
            } else {
                el.style.setProperty('background-image', fallback, 'important');
                el.style.setProperty('background-size', '18px 18px, 100% 100%', 'important');
                el.style.setProperty('background-position', '0 0, 0 0', 'important');
                el.style.setProperty('background-repeat', 'repeat, no-repeat', 'important');
            }
        }

        function wrapCanvasText(ctx, text, x, y, maxWidth, lineHeight, maxLines = 3) {
            const words = String(text || '').trim().split(/\s+/);
            let line = '';
            let lineCount = 0;

            for (let i = 0; i < words.length; i++) {
                const testLine = line ? `${line} ${words[i]}` : words[i];
                if (ctx.measureText(testLine).width > maxWidth && line) {
                    lineCount++;
                    if (lineCount >= maxLines) {
                        ctx.fillText(line.slice(0, Math.max(0, line.length - 1)) + '…', x, y, maxWidth);
                        return;
                    }
                    ctx.fillText(line, x, y, maxWidth);
                    line = words[i];
                    y += lineHeight;
                } else {
                    line = testLine;
                }
            }
            if (line) {
                ctx.fillText(line, x, y, maxWidth);
            }
        }

        function showAlert(message, type = 'info') {
            const box = document.getElementById('globalAlertBox');
            const wrap = document.getElementById('globalAlert');
            const text = document.getElementById('globalAlertText');
            text.textContent = message;
            wrap.classList.remove('hidden');
            box.className = 'rounded-xl px-4 py-3 text-sm font-medium flex items-center justify-between gap-3 border ' +
                (type === 'error'
                    ? 'bg-rose-50 border-rose-200 text-rose-800'
                    : type === 'success'
                        ? 'bg-emerald-50 border-emerald-200 text-emerald-800'
                        : 'bg-slate-100 border-slate-300 text-slate-800');
        }

        function hideAlert() {
            document.getElementById('globalAlert').classList.add('hidden');
        }

        function updateDevInspector(endpoint, reqPayload, resPayload) {
            document.getElementById('devEndpointLabel').textContent = endpoint;
            if (reqPayload !== undefined) {
                document.getElementById('devRequestJson').textContent = JSON.stringify(reqPayload, null, 2);
            }
            if (resPayload !== undefined) {
                document.getElementById('devResponseJson').textContent = JSON.stringify(resPayload, null, 2);
            }
        }

        function applyLanguage(lang) {
            if (!I18N[lang]) lang = 'ro';
            state.lang = lang;
            localStorage.setItem('gorders_voucher_lang', lang);
            document.documentElement.lang = lang;

            document.querySelectorAll('.lang-btn').forEach(btn => {
                const active = btn.dataset.lang === lang;
                btn.className = 'lang-btn px-2.5 py-1 text-xs font-semibold rounded-md transition ' +
                    (active ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-600 hover:text-slate-900');
            });

            document.querySelectorAll('[data-i18n]').forEach(el => {
                const key = el.getAttribute('data-i18n');
                if (I18N[lang][key]) el.textContent = I18N[lang][key];
            });

            const greetingEl = document.getElementById('greetingMessage');
            if (!greetingEl.dataset.touched) {
                greetingEl.value = t('defaultGreeting');
            }

            updateLivePreview();
            if (state.activeVoucherData) {
                renderRecipientVoucher(state.activeVoucherData);
            }
        }

        function buildCheckoutPayload() {
            return {
                amount: Number(document.getElementById('amountInput').value) || 0,
                currency_code: 'MDL',
                theme_code: state.themeCode,
                buyer_name: document.getElementById('buyerName').value.trim(),
                buyer_email: document.getElementById('buyerEmail').value.trim(),
                buyer_phone: document.getElementById('buyerPhone').value.trim(),
                recipient_name: document.getElementById('recipientName').value.trim(),
                recipient_phone: document.getElementById('recipientPhone').value.trim(),
                greeting_message: document.getElementById('greetingMessage').value.trim(),
                language: state.lang,
                protect_with_pin: document.getElementById('protectWithPin').checked
            };
        }

        function updateLivePreview() {
            
            const amount = Number(document.getElementById('amountInput').value) || 0;
            state.amount = amount;

            document.querySelectorAll('.preset-btn').forEach(btn => {
                const isSelected = Number(btn.dataset.amount) === amount;
                btn.className = 'preset-btn py-2.5 px-3 rounded-xl border text-sm font-bold transition ' +
                    (isSelected
                        ? 'border-emerald-600 bg-emerald-50 text-emerald-800 ring-2 ring-emerald-500/30'
                        : 'border-slate-200 bg-white text-slate-700 hover:border-slate-300');
            });

            document.querySelectorAll('.theme-btn').forEach(btn => {
                const isSelected = btn.dataset.theme === state.themeCode;
                btn.className = 'theme-btn p-2.5 rounded-xl border text-left transition flex items-center gap-2 ' +
                    (isSelected
                        ? 'border-emerald-600 bg-emerald-50/60 ring-2 ring-emerald-500/30'
                        : 'border-slate-200 bg-white hover:border-slate-300');
            });

            const theme = THEMES[state.themeCode] || THEMES.emerald;
            const card = document.getElementById('previewCard');
            card.className = 'rounded-2xl p-6 sm:p-7 text-white shadow-xl relative overflow-hidden transition-all duration-300';
            applyCardGradient(card, theme);

            document.getElementById('previewAmount').textContent = amount.toLocaleString('ro-RO');
            const recName = document.getElementById('recipientName').value.trim();
            document.getElementById('previewRecipient').textContent = recName || 'Elena Popescu';
            document.getElementById('previewGreeting').textContent = document.getElementById('greetingMessage').value.trim() || t('defaultGreeting');

            const splitEl = document.getElementById('splitRuleText');
            splitEl.textContent = amount >= 2000 ? t('splitAllowed') : t('splitSingle');

            updateDevInspector('POST /api/v1/public/vouchers/checkout', buildCheckoutPayload());
        }
        
        async function handleCheckoutSubmit(e) {
            e.preventDefault();
            hideAlert();

            const payload = buildCheckoutPayload();
            if (payload.amount < 200 || payload.amount > 10000 || payload.amount % 100 !== 0) {
                showAlert(t('errAmountRange'), 'error');
                return;
            }
            if (!payload.buyer_name || !payload.buyer_email || !payload.buyer_phone) {
                showAlert(t('errBuyerRequired'), 'error');
                return;
            }

            const btn = document.getElementById('checkoutSubmitBtn');
            btn.disabled = true;
            btn.classList.add('opacity-60');

            try {
                const res = await fetch(`${API_BASE}/checkout`, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(payload)
                });
                const data = await res.json();
                updateDevInspector('POST /api/v1/public/vouchers/checkout', payload, data);

                if (!res.ok) {
                    throw new Error(data.error || `HTTP ${res.status}`);
                }

                state.createdVoucher = data.voucher;
                document.getElementById('createdVoucherCode').textContent = data.voucher.code;

                const passBox = document.getElementById('linkPasswordAlert');
                if (data.link_password) {
                    document.getElementById('createdLinkPassword').textContent = data.link_password;
                    passBox.classList.remove('hidden');
                } else {
                    passBox.classList.add('hidden');
                }

                const payBox = document.getElementById('paymentBox');
                payBox.classList.remove('hidden');
                payBox.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
            } catch (err) {
                showAlert(err.message, 'error');
            } finally {
                btn.disabled = false;
                btn.classList.remove('opacity-60');
            }
        }

        async function handleConfirmPayment() {
            if (!state.createdVoucher || !state.createdVoucher.token) return;
            hideAlert();

            const btn = document.getElementById('confirmPaymentBtn');
            btn.disabled = true;
            btn.classList.add('opacity-60');

            const webhookPayload = {
                token: state.createdVoucher.token,
                payment_ref: `WEB-${Date.now()}`
            };

            try {
                const res = await fetch(`${API_BASE}/webhook/payment`, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(webhookPayload)
                });
                const data = await res.json();
                updateDevInspector('POST /api/v1/public/vouchers/webhook/payment', webhookPayload, data);

                if (!res.ok) {
                    throw new Error(data.error || `HTTP ${res.status}`);
                }

                showAlert(t('msgActivated'), 'success');
                navigateToGift(data.token || state.createdVoucher.token);
            } catch (err) {
                showAlert(err.message, 'error');
            } finally {
                btn.disabled = false;
                btn.classList.remove('opacity-60');
            }
        }

        function navigateToGift(token) {
            if (!token) return;
            const cleanToken = token.trim().replace(/^.*\/gift\//, '').replace(/[^a-zA-Z0-9_-]/g, '');
            if (!cleanToken) return;

            window.history.pushState({ token: cleanToken }, '', `/gift/${cleanToken}`);
            openRecipientView(cleanToken);
        }

        function openStoreView() {
            stopPolling();
            state.activeToken = null;
            state.activeVoucherData = null;
            window.history.pushState({}, '', '/');
            document.getElementById('recipientView').classList.add('hidden');
            document.getElementById('storeView').classList.remove('hidden');
        }

        function openRecipientView(token) {
            state.activeToken = token;
            document.getElementById('storeView').classList.add('hidden');
            document.getElementById('recipientView').classList.remove('hidden');
            loadVoucherByToken(token, false);
            startPolling(token);
        }

        function startPolling(token) {
            stopPolling();
            state.pollTimer = setInterval(() => {
                if (state.activeToken === token && !document.hidden) {
                    loadVoucherByToken(token, true);
                }
            }, 4000);
        }

        function stopPolling() {
            if (state.pollTimer) {
                clearInterval(state.pollTimer);
                state.pollTimer = null;
            }
            if (state.countdownTimer) {
                clearInterval(state.countdownTimer);
                state.countdownTimer = null;
            }
        }

        async function loadVoucherByToken(token, silent = false) {
            try {
                const res = await fetch(`${API_BASE}/${encodeURIComponent(token)}`);
                const data = await res.json();
                if (!silent) {
                    updateDevInspector(`GET /api/v1/public/vouchers/${token}`, { token }, data);
                }

                if (!res.ok) {
                    if (!silent) showAlert(data.error || `HTTP ${res.status}`, 'error');
                    return;
                }

                state.activeVoucherData = data;
                renderRecipientVoucher(data);
            } catch (err) {
                if (!silent) showAlert(err.message, 'error');
            }
        }

        function renderRecipientVoucher(v) {
            const currency = v.currency_code || 'MDL';
            const theme = resolveVoucherTheme(v);

            // Aplică exact tema voucherului pe bannerul cardului
            const banner = document.getElementById('giftHeaderBanner');
            banner.className = 'p-6 sm:p-8 text-white relative overflow-hidden transition-all duration-300';
            applyCardGradient(banner, theme);

            document.getElementById('giftRecipientName').textContent = v.recipient_name || '—';
            document.getElementById('giftGreetingMessage').textContent = v.greeting_message || t('defaultGreeting');
            document.getElementById('giftRemainingBalance').textContent = formatMoney(v.remaining_balance, currency);
            document.getElementById('giftInitialAmount').textContent = formatMoney(v.initial_amount, currency);

            const expDate = v.expires_at ? new Date(v.expires_at).toLocaleDateString(state.lang === 'ru' ? 'ru-RU' : state.lang === 'en' ? 'en-US' : 'ro-RO') : '—';
            document.getElementById('giftExpiresAt').textContent = expDate;

            const statusLabel = (I18N[state.lang].statusMap && I18N[state.lang].statusMap[v.status]) || v.status;
            const badge = document.getElementById('giftStatusBadge');
            badge.textContent = statusLabel;

            document.getElementById('giftCodeText').textContent = v.code;
            document.getElementById('giftPinCode').textContent = v.pin_code || '—';

            const splitInfo = document.getElementById('giftSplitInfo');
            if (v.can_split) {
                const minVal = Number(v.min_spend_amount || 0);
                splitInfo.textContent = (minVal > 0 && minVal !== 1000)
                    ? `${t('splitAllowed')} (Min: ${formatMoney(minVal, currency)})`
                    : t('splitAllowed');
            } else {
                splitInfo.textContent = t('splitSingle');
            }

            // Render QR code encoding v.code
            const qrBox = document.getElementById('qrcodeContainer');
            if (qrBox.dataset.renderedCode !== v.code) {
                qrBox.innerHTML = '';
                new QRCode(qrBox, {
                    text: v.code,
                    width: 156,
                    height: 156,
                    colorDark: '#0f172a',
                    colorLight: '#ffffff',
                    correctLevel: QRCode.CorrectLevel.M
                });
                qrBox.dataset.renderedCode = v.code;
            }

            // Share links
            const giftUrl = `${window.location.origin}/gift/${v.token}`;
            const shareBody = encodeURIComponent(`${t('shareText')} ${giftUrl}`);
            document.getElementById('shareWhatsapp').href = `https://wa.me/?text=${shareBody}`;
            document.getElementById('shareTelegram').href = `https://t.me/share/url?url=${encodeURIComponent(giftUrl)}&text=${encodeURIComponent(t('shareText'))}`;
            document.getElementById('shareViber').href = `viber://forward?text=${shareBody}`;

            // Live Pending Spend Confirmation Card
            const pendingCard = document.getElementById('pendingSpendCard');
            const ptx = v.pending_transaction;
            if (ptx && ptx.status === 'pending_confirmation') {
                pendingCard.classList.remove('hidden');
                document.getElementById('pendingPartnerName').textContent = ptx.partner_name || 'Partner POS';
                document.getElementById('pendingAmount').textContent = formatMoney(ptx.amount, currency);
                document.getElementById('pendingBalanceAfter').textContent = formatMoney(ptx.balance_after, currency);

                const smsWrap = document.getElementById('smsCodeWrapper');
                if (ptx.confirmation_method === 'sms_code') {
                    smsWrap.classList.remove('hidden');
                } else {
                    smsWrap.classList.add('hidden');
                }

                startPendingCountdown(ptx.confirm_expires_at);
            } else {
                pendingCard.classList.add('hidden');
                if (state.countdownTimer) {
                    clearInterval(state.countdownTimer);
                    state.countdownTimer = null;
                }
            }

            // Render History
            const historyEl = document.getElementById('historyList');
            if (!v.history || v.history.length === 0) {
                historyEl.innerHTML = `<p class="text-xs text-slate-500">${escapeHtml(t('noHistory'))}</p>`;
            } else {
                historyEl.innerHTML = v.history.map(item => {
                    const dt = item.confirmed_at ? new Date(item.confirmed_at).toLocaleString() : '';
                    const isCancelled = item.status === 'cancelled';
                    return `
            <div class="flex items-center justify-between p-3.5 rounded-xl border border-slate-200 bg-slate-50/70">
              <div>
                <p class="text-sm font-bold text-slate-900">${escapeHtml(item.partner_name || 'Partner')}</p>
                <p class="text-xs text-slate-500">${escapeHtml(dt)} • <span class="uppercase font-semibold">${escapeHtml(item.status)}</span></p>
              </div>
              <div class="text-right">
                <p class="text-sm font-extrabold ${isCancelled ? 'text-slate-400 line-through' : 'text-rose-600'}">-${escapeHtml(formatMoney(item.amount, currency))}</p>
                <p class="text-[11px] text-slate-500">${escapeHtml(t('balanceAfterLabel'))}: ${escapeHtml(formatMoney(item.balance_after, currency))}</p>
              </div>
            </div>
          `;
                }).join('');
            }
        }

        function startPendingCountdown(expiresAtIso) {
            if (state.countdownTimer) clearInterval(state.countdownTimer);
            const target = new Date(expiresAtIso).getTime();

            const tick = () => {
                const diff = Math.max(0, Math.floor((target - Date.now()) / 1000));
                const mins = String(Math.floor(diff / 60)).padStart(2, '0');
                const secs = String(diff % 60).padStart(2, '0');
                document.getElementById('pendingCountdown').textContent = `${mins}:${secs}`;
                if (diff === 0 && state.activeToken) {
                    clearInterval(state.countdownTimer);
                    loadVoucherByToken(state.activeToken, true);
                }
            };
            tick();
            state.countdownTimer = setInterval(tick, 1000);
        }

        async function handleConfirmSpend() {
            const v = state.activeVoucherData;
            if (!v || !v.pending_transaction) return;

            const btn = document.getElementById('confirmSpendBtn');
            btn.disabled = true;
            btn.classList.add('opacity-60');

            const payload = {
                transaction_uuid: v.pending_transaction.uuid,
                sms_code: document.getElementById('smsCodeInput').value.trim()
            };

            try {
                const res = await fetch(`${API_BASE}/${encodeURIComponent(v.token)}/confirm-spend`, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(payload)
                });
                const data = await res.json();
                updateDevInspector(`POST /api/v1/public/vouchers/${v.token}/confirm-spend`, payload, data);

                if (!res.ok) {
                    throw new Error(data.error || `HTTP ${res.status}`);
                }

                document.getElementById('smsCodeInput').value = '';
                showAlert(t('msgSpendConfirmed'), 'success');
                await loadVoucherByToken(v.token, true);
            } catch (err) {
                showAlert(err.message, 'error');
            } finally {
                btn.disabled = false;
                btn.classList.remove('opacity-60');
            }
        }

        const CARD_BG_CACHE = new Map();

            function loadCardImage(src) {
                if (!src) return Promise.reject(new Error('No src'));
                if (CARD_BG_CACHE.has(src)) return CARD_BG_CACHE.get(src);

                const p = new Promise((resolve, reject) => {
                    const img = new Image();
                    if (/^https?:\/\//i.test(src) && !src.startsWith(location.origin)) {
                        img.crossOrigin = 'anonymous';
                    }
                    img.onload = () => resolve(img);
                    img.onerror = (err) => {
                        CARD_BG_CACHE.delete(src);
                        reject(err);
                    };
                    img.src = src;
                });

                CARD_BG_CACHE.set(src, p);
                return p;
            }

            function drawCover(ctx, img, targetW, targetH) {
                const natW = img.naturalWidth || img.width;
                const natH = img.naturalHeight || img.height;
                if (!natW || !natH) {
                    ctx.drawImage(img, 0, 0, targetW, targetH);
                    return;
                }

                const imgRatio = natW / natH;
                const boxRatio = targetW / targetH;
                let sw, sh, sx, sy;

                if (imgRatio > boxRatio) {
                    sh = natH;
                    sw = sh * boxRatio;
                    sx = (natW - sw) / 2;
                    sy = 0;
                } else {
                    sw = natW;
                    sh = sw / boxRatio;
                    sx = 0;
                    sy = (natH - sh) / 2;
                }
                ctx.drawImage(img, sx, sy, sw, sh, 0, 0, targetW, targetH);
            }

            function wrapCanvasText(ctx, text, x, y, maxWidth, lineHeight, maxLines) {
                const words = String(text || '').trim().split(/\s+/);
                let line = '';
                let lines = 0;

                for (let i = 0; i < words.length; i++) {
                    const testLine = line ? `${line} ${words[i]}` : words[i];
                    if (ctx.measureText(testLine).width > maxWidth && line) {
                        lines++;
                        if (lines >= maxLines) {
                            ctx.fillText(`${line}...`, x, y);
                            return;
                        }
                        ctx.fillText(line, x, y);
                        line = words[i];
                        y += lineHeight;
                    } else {
                        line = testLine;
                    }
                }
                if (line) ctx.fillText(line, x, y);
            }

            async function downloadCertificatePng() {
                const v = state.activeVoucherData;
                if (!v) return;

                const canvas = document.getElementById('exportCanvas');
                const ctx = canvas.getContext('2d');
                const theme = resolveVoucherTheme(v);

                // SVG background (with gradient fallback)
                try {
                    const bgImg = await loadCardImage(theme.bg);
                    drawCover(ctx, bgImg, canvas.width, canvas.height);
                } catch {
                    const grad = ctx.createLinearGradient(0, 0, canvas.width, canvas.height);
                    grad.addColorStop(0, theme.from);
                    grad.addColorStop(1, theme.to);
                    ctx.fillStyle = grad;
                    ctx.fillRect(0, 0, canvas.width, canvas.height);
                }

                // Subtle card frame
                ctx.strokeStyle = 'rgba(255,255,255,0.25)';
                ctx.lineWidth = 3;
                ctx.strokeRect(32, 32, canvas.width - 64, canvas.height - 64);

                // Brand & Title
                ctx.fillStyle = 'rgba(255,255,255,0.8)';
                ctx.font = 'bold 20px Inter, sans-serif';
                ctx.fillText(t('cardHeader').toUpperCase(), 70, 95);

                ctx.fillStyle = '#ffffff';
                ctx.font = '800 42px Inter, sans-serif';
                ctx.fillText('ServiDar', 70, 145);

                // Balance / Nominal
                ctx.fillStyle = 'rgba(255,255,255,0.8)';
                ctx.font = '600 20px Inter, sans-serif';
                ctx.fillText(t('availableBalanceLabel'), 70, 225);

                ctx.fillStyle = '#ffffff';
                ctx.font = '800 72px Inter, sans-serif';
                ctx.fillText(formatMoney(v.remaining_balance, v.currency_code || 'MDL'), 70, 300);

                // Recipient & Greeting (wrap at 640px so text never hits QR box at x=750)
                ctx.font = '600 22px Inter, sans-serif';
                ctx.fillStyle = 'rgba(255,255,255,0.9)';
                ctx.fillText(`${t('forLabel')} ${v.recipient_name || '—'}`, 70, 375);

                ctx.font = 'italic 22px Inter, sans-serif';
                ctx.fillStyle = '#ffffff';
                wrapCanvasText(ctx, v.greeting_message || t('defaultGreeting'), 70, 420, 640, 30, 3);

                // Code & PIN footer
                ctx.font = 'bold 22px monospace';
                ctx.fillStyle = '#ffffff';
                ctx.fillText(`CODE: ${v.code}   |   PIN: ${v.pin_code}`, 70, 535);

                // Draw generated QR image on right side
                const qrImg = document.querySelector('#qrcodeContainer img') || document.querySelector('#qrcodeContainer canvas');
                if (qrImg) {
                    ctx.fillStyle = '#ffffff';
                    ctx.fillRect(750, 155, 250, 250);
                    ctx.drawImage(qrImg, 765, 170, 220, 220);
                }

                const link = document.createElement('a');
                link.download = `${v.code || 'ServiDar-Voucher'}.png`;
                link.href = canvas.toDataURL('image/png');
                link.click();
            }
            
        function downloadCertificatePng() {
            const v = state.activeVoucherData;
            if (!v) return;

            const canvas = document.getElementById('exportCanvas');
            const ctx = canvas.getContext('2d');
            const theme = resolveVoucherTheme(v);

            // Gradient background matching voucher theme
            const grad = ctx.createLinearGradient(0, 0, canvas.width, canvas.height);
            grad.addColorStop(0, theme.from);
            grad.addColorStop(1, theme.to);
            ctx.fillStyle = grad;
            ctx.fillRect(0, 0, canvas.width, canvas.height);

            // Subtle dot pattern matching card-pattern
            ctx.fillStyle = 'rgba(255,255,255,0.10)';
            for (let x = 18; x < canvas.width; x += 22) {
                for (let y = 18; y < canvas.height; y += 22) {
                    ctx.beginPath();
                    ctx.arc(x, y, 1.3, 0, Math.PI * 2);
                    ctx.fill();
                }
            }

            // Subtle card frame
            ctx.strokeStyle = 'rgba(255,255,255,0.25)';
            ctx.lineWidth = 3;
            ctx.strokeRect(32, 32, canvas.width - 64, canvas.height - 64);

            // Brand & Title
            ctx.fillStyle = 'rgba(255,255,255,0.8)';
            ctx.font = 'bold 20px Inter, sans-serif';
            ctx.fillText(t('cardHeader').toUpperCase(), 70, 95);

            ctx.fillStyle = '#ffffff';
            ctx.font = '800 42px Inter, sans-serif';
            ctx.fillText('ServiDar', 70, 145);

            // Balance / Nominal
            ctx.fillStyle = 'rgba(255,255,255,0.8)';
            ctx.font = '600 20px Inter, sans-serif';
            ctx.fillText(t('availableBalanceLabel'), 70, 225);

            ctx.fillStyle = '#ffffff';
            ctx.font = '800 72px Inter, sans-serif';
            ctx.fillText(formatMoney(v.remaining_balance, v.currency_code || 'MDL'), 70, 300);

            // Recipient & Greeting (wrapped so it never collides with QR)
            ctx.font = '600 22px Inter, sans-serif';
            ctx.fillStyle = 'rgba(255,255,255,0.9)';
            ctx.fillText(`${t('forLabel')} ${v.recipient_name || '—'}`, 70, 375, 640);

            ctx.font = 'italic 22px Inter, sans-serif';
            ctx.fillStyle = '#ffffff';
            const msg = v.greeting_message || t('defaultGreeting');
            wrapCanvasText(ctx, msg, 70, 420, 640, 30, 3);

            // Code & PIN footer
            ctx.font = 'bold 22px monospace';
            ctx.fillStyle = '#ffffff';
            ctx.fillText(`CODE: ${v.code}   |   PIN: ${v.pin_code}`, 70, 535);

            // Draw generated QR image on right side (prefer loaded <img>, fallback to <canvas>)
            const qrImgEl = document.querySelector('#qrcodeContainer img');
            const qrCanvasEl = document.querySelector('#qrcodeContainer canvas');
            const qrSource = (qrImgEl && qrImgEl.complete && qrImgEl.naturalWidth > 0) ? qrImgEl : qrCanvasEl;
            if (qrSource) {
                ctx.fillStyle = '#ffffff';
                ctx.fillRect(750, 155, 250, 250);
                ctx.drawImage(qrSource, 765, 170, 220, 220);
            }

            const link = document.createElement('a');
            link.download = `${v.code || 'ServiDar-Voucher'}.png`;
            link.href = canvas.toDataURL('image/png');
            link.click();
        }

        // Event Bindings
        document.querySelectorAll('.lang-btn').forEach(btn => {
            btn.addEventListener('click', () => applyLanguage(btn.dataset.lang));
        });

        document.querySelectorAll('.preset-btn').forEach(btn => {
            btn.addEventListener('click', () => {
                document.getElementById('amountInput').value = btn.dataset.amount;
                updateLivePreview();
            });
        });

        document.querySelectorAll('.theme-btn').forEach(btn => {
            btn.addEventListener('click', () => {
                state.themeCode = btn.dataset.theme;
                updateLivePreview();
            });
        });

        document.getElementById('amountInput').addEventListener('input', updateLivePreview);
        document.getElementById('recipientName').addEventListener('input', updateLivePreview);
        document.getElementById('greetingMessage').addEventListener('input', (e) => {
            e.target.dataset.touched = '1';
            updateLivePreview();
        });

        document.getElementById('checkoutForm').addEventListener('submit', handleCheckoutSubmit);
        document.getElementById('confirmPaymentBtn').addEventListener('click', handleConfirmPayment);
        document.getElementById('confirmSpendBtn').addEventListener('click', handleConfirmSpend);
        document.getElementById('refreshVoucherBtn').addEventListener('click', () => {
            if (state.activeToken) loadVoucherByToken(state.activeToken, false);
        });

        document.getElementById('openTokenBtn').addEventListener('click', () => {
            const val = document.getElementById('manualTokenInput').value;
            if (val) navigateToGift(val);
        });

        document.getElementById('navStoreBtn').addEventListener('click', openStoreView);
        document.getElementById('brandHomeLink').addEventListener('click', (e) => {
            e.preventDefault();
            openStoreView();
        });

        document.getElementById('toggleDevBtn').addEventListener('click', () => {
            document.getElementById('devDrawer').classList.toggle('hidden');
        });

        document.getElementById('copyPinBtn').addEventListener('click', async () => {
            if (!state.activeVoucherData) return;
            await navigator.clipboard.writeText(state.activeVoucherData.pin_code || '');
            showAlert(t('copiedToast'), 'success');
        });

        document.getElementById('copyLinkBtn').addEventListener('click', async () => {
            if (!state.activeVoucherData) return;
            await navigator.clipboard.writeText(`${window.location.origin}/gift/${state.activeVoucherData.token}`);
            showAlert(t('copiedToast'), 'success');
        });

        document.getElementById('downloadPngBtn').addEventListener('click', downloadCertificatePng);

        window.addEventListener('popstate', () => {
            const match = window.location.pathname.match(/^\/gift\/([a-zA-Z0-9_-]+)/);
            if (match) {
                openRecipientView(match[1]);
            } else {
                openStoreView();
            }
        });

        // Initial Boot
        applyLanguage(state.lang);
        const initialPathMatch = window.location.pathname.match(/^\/gift\/([a-zA-Z0-9_-]+)/);
        const initialQueryToken = new URLSearchParams(window.location.search).get('token');
        if (initialPathMatch) {
            openRecipientView(initialPathMatch[1]);
        } else if (initialQueryToken) {
            navigateToGift(initialQueryToken);
        }
    </script>
</body>

</html>