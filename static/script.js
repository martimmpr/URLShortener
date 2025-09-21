async function shortenUrl() {
    const urlInput = document.getElementById('urlInput');
    const url = urlInput.value.trim();
    
    if (!url) {
        alert('Please enter a valid URL.');
        return;
    }
    
    try {
        const response = await fetch('/api/shorten', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ url: url }),
        });
        
        const data = await response.json();
        
        if (response.ok) {
            document.getElementById('shortUrl').value = data.short_url;
            document.getElementById('result').classList.remove('hidden');
            urlInput.value = '';
            showMessage('URL shortened successfully!', 'success');
        } else {
            alert(data.error || 'Error shortening URL.');
        }
    } catch (error) {
        alert('Connection error with server.');
    }
}

function copyToClipboard() {
    const shortUrl = document.getElementById('shortUrl');
    shortUrl.select();
    shortUrl.setSelectionRange(0, 99999);
    
    navigator.clipboard.writeText(shortUrl.value).then(() => {
        showMessage('URL copied to clipboard!', 'success');
    }).catch(() => {
        document.execCommand('copy');
        showMessage('URL copied to clipboard!', 'success');
    });
}

function showMessage(message, type) {
    const existingMessages = document.querySelectorAll('.success-message, .error-message');
    existingMessages.forEach(msg => msg.remove());
    
    const messageDiv = document.createElement('div');
    messageDiv.className = type === 'success' ? 'success-message' : 'error-message';
    messageDiv.textContent = message;
    
    const result = document.getElementById('result');
    result.appendChild(messageDiv);
    
    setTimeout(() => {
        messageDiv.remove();
    }, 3000);
}

document.getElementById('urlInput').addEventListener('keypress', function(e) {
    if (e.key === 'Enter') {
        shortenUrl();
    }
});