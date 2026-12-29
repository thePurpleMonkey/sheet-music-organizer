/*
* Javascript to show and hide cookie banner using localstroage
*/

/**
 * Shows the Cookie banner 
 */
function showCookieBanner(){
    let cookieBanner = document.getElementsByClassName("nk-cookie-banner")[0];
    cookieBanner.style.display = "block";
}

/**
 * Hides the Cookie banner and saves the value to localstorage
 */
function hideCookieBanner(){
    try {
        localStorage.setItem("web_dev_isCookieAccepted", "yes");
    } catch (err) {
        // Still dismiss the banner for this page if storage is unavailable.
    }

    let cookieBanner = document.getElementsByClassName("nk-cookie-banner")[0];
    cookieBanner.style.display = "none";
}

/**
 * Checks the localstorage and shows Cookie banner based on it.
 */
function initializeCookieBanner(){
    let isCookieAccepted = "no";
    try {
        // Keep existing settings, including any tutorial dismissals awaiting migration.
        isCookieAccepted = localStorage.getItem("web_dev_isCookieAccepted");
        if (isCookieAccepted === null) {
            localStorage.setItem("web_dev_isCookieAccepted", "no");
        }
    } catch (err) {
        // Show the banner when storage is unavailable.
    }
    if (isCookieAccepted !== "yes") {
        showCookieBanner();
    }
}

// Assigning values to window object
window.addEventListener("load", initializeCookieBanner);
window.nk_hideCookieBanner = hideCookieBanner;
