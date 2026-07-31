document.getElementById("fetch-data").addEventListener("click", async () => {
  const cookieList = document.getElementById("cookie-list");
  const storageList = document.getElementById("storage-list");

  // Clear previous results and show loading
  cookieList.textContent = "Loading cookies...";
  storageList.textContent = "Loading local storage...";

  // Get the active browser tab
  const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
  if (!tab || !tab.url) {
    cookieList.textContent = "Cannot access this page type.";
    storageList.textContent = "Cannot access this page type.";
    return;
  }

  // --- 1. FETCH COOKIES (Using Full URL) ---
  chrome.cookies.getAll({ url: tab.url }, (cookies) => {
    // Check for permissions or API errors
    if (chrome.runtime.lastError) {
      cookieList.textContent = `Error: ${chrome.runtime.lastError.message}`;
      return;
    }

    if (!cookies || cookies.length === 0) {
      cookieList.textContent = "No cookies found for this page.";
      return;
    }

    cookieList.textContent = ""; // Clear loading text
    cookies.forEach((cookie) => {
      const isHttpOnly = cookie.httpOnly ? " [HttpOnly]" : "";
      cookieList.textContent += `${cookie.name}: ${cookie.value}${isHttpOnly}\n\n`;
    });
  });

  // --- 2. FETCH LOCAL STORAGE ---
  chrome.scripting.executeScript(
    {
      target: { tabId: tab.id },
      func: () => {
        return { ...localStorage };
      },
    },
    (results) => {
      if (chrome.runtime.lastError) {
        storageList.textContent = `Error: ${chrome.runtime.lastError.message}`;
        return;
      }

      if (!results || results.length === 0 || !results[0].result) {
        storageList.textContent = "Could not read Local Storage data.";
        return;
      }

      const storageData = results[0].result;
      if (Object.keys(storageData).length === 0) {
        storageList.textContent = "Local Storage is empty for this site.";
        return;
      }

      storageList.textContent = ""; // Clear loading text
      for (const [key, value] of Object.entries(storageData)) {
        storageList.textContent += `${key}: ${value}\n\n`;
      }
    },
  );
});
