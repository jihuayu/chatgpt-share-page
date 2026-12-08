(function () {
  "use strict";

  var form = document.getElementById("import-form");
  var submitButton = document.getElementById("submit-button");
  var errorBox = document.getElementById("form-error");
  var emptyResult = document.getElementById("empty-result");
  var snapshotResult = document.getElementById("snapshot-result");
  var tokenSection = document.getElementById("token-section");
  var existingNote = document.getElementById("existing-note");
  var steps = Array.prototype.slice.call(
    document.querySelectorAll("[data-step]"),
  );
  var timezone = document.getElementById("timezone");

  try {
    timezone.value = Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";
  } catch (error) {
    timezone.value = "UTC";
  }

  function setProgress(activeIndex) {
    steps.forEach(function (step, index) {
      step.removeAttribute("data-state");
      if (index < activeIndex) {
        step.setAttribute("data-state", "done");
      } else if (index === activeIndex) {
        step.setAttribute("data-state", "active");
      }
    });
  }

  function validateShareURL(rawURL) {
    var parsed;
    try {
      parsed = new URL(rawURL);
    } catch (error) {
      throw new Error("请粘贴完整的 AI 对话公开分享链接。");
    }
    var host = parsed.hostname.toLowerCase();
    var chatGPTHost =
      host === "chatgpt.com" ||
      host === "www.chatgpt.com" ||
      host === "chat.openai.com" ||
      host === "www.chat.openai.com";
    var allowedPath =
      (chatGPTHost && /^\/(?:share|s)\/[a-zA-Z0-9_-]+\/?$/.test(parsed.pathname)) ||
      (host === "gemini.google.com" && /^\/share\/[a-zA-Z0-9]+\/?$/.test(parsed.pathname)) ||
      (host === "share.gemini.google" && /^\/[a-zA-Z0-9]+\/?$/.test(parsed.pathname)) ||
      (host === "g.co" && /^\/gemini\/share\/[a-zA-Z0-9]+\/?$/.test(parsed.pathname)) ||
      (host === "chat.deepseek.com" && /^\/share\/[a-zA-Z0-9_-]+\/?$/.test(parsed.pathname)) ||
      ((host === "doubao.com" || host === "www.doubao.com") && /^\/thread\/[a-zA-Z0-9_-]+\/?$/.test(parsed.pathname)) ||
      (host === "claude.ai" && /^\/share\/[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}\/?$/.test(parsed.pathname));
    if (
      parsed.protocol !== "https:" ||
      parsed.username || parsed.password || parsed.port ||
      !allowedPath
    ) {
      throw new Error(
        "请使用 ChatGPT、Gemini、Claude、DeepSeek 或豆包的 HTTPS 公开分享链接。",
      );
    }
  }

  function displayError(message) {
    errorBox.textContent = message;
    errorBox.hidden = false;
    setProgress(-1);
  }

  function setOutput(id, value) {
    document.getElementById(id).value = value || "";
  }

  function showResult(result) {
    emptyResult.hidden = true;
    snapshotResult.hidden = false;
    existingNote.hidden = !result.existing;
    tokenSection.hidden = !result.admin_token;

    document.getElementById("result-badge").textContent = result.existing
      ? "已有分享页"
      : "已生成";
    document.getElementById("result-summary").textContent = result.existing
      ? "可以直接复制链接分享"
      : "对话已保存，可以分享了";
    document.getElementById("result-name").textContent =
      result.title || "未命名对话";
    document.getElementById("result-revision").textContent =
      result.revision || "";
    document.getElementById("result-messages").textContent = String(
      result.message_count || 0,
    );
    setOutput("page-url", result.page_url);
    setOutput("embed-url", result.embed_url);
    document.getElementById("page-open").href = result.page_url || "#";
    document.getElementById("embed-open").href = result.embed_url || "#";
    document.getElementById("admin-token").textContent =
      result.admin_token || "";
  }

  async function copyText(value, button) {
    if (!value) {
      return;
    }
    if (navigator.clipboard && navigator.clipboard.writeText) {
      await navigator.clipboard.writeText(value);
    } else {
      var textarea = document.createElement("textarea");
      textarea.value = value;
      textarea.style.position = "fixed";
      textarea.style.opacity = "0";
      document.body.appendChild(textarea);
      textarea.select();
      document.execCommand("copy");
      textarea.remove();
    }
    var original = button.textContent;
    button.textContent = "已复制";
    window.setTimeout(function () {
      button.textContent = original;
    }, 1400);
  }

  document.addEventListener("click", function (event) {
    var button = event.target.closest("[data-copy-target]");
    if (!button) {
      return;
    }
    var target = document.getElementById(
      button.getAttribute("data-copy-target"),
    );
    var value = target.value !== undefined ? target.value : target.textContent;
    copyText(value, button).catch(function () {
      displayError("无法访问剪贴板，请选中链接手动复制。");
    });
  });

  form.addEventListener("submit", async function (event) {
    event.preventDefault();
    errorBox.hidden = true;
    var shareURL = document.getElementById("share-url").value.trim();

    try {
      setProgress(0);
      validateShareURL(shareURL);
    } catch (error) {
      displayError(error.message);
      document.getElementById("share-url").focus();
      return;
    }

    var timeoutValue = Number(document.getElementById("timeout").value || 0);
    if (
      !Number.isInteger(timeoutValue) ||
      timeoutValue < 0 ||
      timeoutValue > 300
    ) {
      displayError("等待时间需要是 0 至 300 之间的整数。");
      return;
    }

    var payload = {
      url: shareURL,
      title: document.getElementById("snapshot-title").value.trim(),
      include_hidden: document.getElementById("include-hidden").checked,
      all_nodes: document.getElementById("all-nodes").checked,
      timezone: timezone.value.trim() || "UTC",
      timeout_seconds: timeoutValue,
    };

    submitButton.disabled = true;
    submitButton.textContent = "正在生成…";
    document.getElementById("result-pane").hidden = false;
    emptyResult.hidden = false;
    snapshotResult.hidden = true;
    setProgress(1);

    try {
      var response = await fetch("/api/v1/snapshots", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });
      var result = await response.json();
      if (!response.ok) {
        var message = result && result.error && result.error.message;
        throw new Error(message || "生成失败，请确认链接可公开访问后重试。");
      }
      setProgress(3);
      showResult(result);
    } catch (error) {
      emptyResult.hidden = true;
      document.getElementById("result-pane").hidden = true;
      displayError(error.message || "生成失败，请稍后重试。");
    } finally {
      submitButton.disabled = false;
      submitButton.textContent = "生成分享页 →";
    }
  });
})();
