// Function that runs directly on the webpage
function getLocalStorageData() {
  // Returns all key-value pairs from the site's Local Storage
  return { ...localStorage };
}

// Call this function when the user opens your extension popup or clicks a button
chrome.tabs.query({ active: true, currentWindow: true }, (tabs) => {
  const activeTab = tabs[0];

  chrome.scripting.executeScript(
    {
      target: { tabId: activeTab.id },
      func: getLocalStorageData,
    },
    (results) => {
      if (results && results[0]) {
        const storageData = results[0].result;
        console.log("Local Storage Data:", storageData);
      }
    },
  );
});
