package report

// getCSS returns the CSS stylesheet for the dashboard
func getCSS() string {
	return `
* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

body {
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'Roboto', 'Oxygen', 'Ubuntu', 'Cantarell', 'Fira Sans', 'Droid Sans', 'Helvetica Neue', sans-serif;
    -webkit-font-smoothing: antialiased;
    -moz-osx-font-smoothing: grayscale;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 50%, #f093fb 100%);
    background-attachment: fixed;
    background-size: 200% 200%;
    animation: gradientShift 15s ease infinite;
    color: #1a1a1a;
    line-height: 1.6;
    min-height: 100vh;
}

@keyframes gradientShift {
    0% { background-position: 0% 50%; }
    50% { background-position: 100% 50%; }
    100% { background-position: 0% 50%; }
}

.container {
    max-width: 1400px;
    margin: 0 auto;
    padding: 40px 24px;
}

.header {
    background: rgba(255, 255, 255, 0.95);
    backdrop-filter: blur(20px);
    border-radius: 24px;
    padding: 0;
    margin-bottom: 32px;
    box-shadow: 0 20px 60px rgba(0, 0, 0, 0.15);
    border: 1px solid rgba(255, 255, 255, 0.3);
    overflow: hidden;
}

.header-content {
    padding: 40px;
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 24px;
}

.title {
    font-size: 42px;
    font-weight: 800;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 50%, #f093fb 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
    margin-bottom: 12px;
    letter-spacing: -1px;
    line-height: 1.2;
}

.meta {
    color: #666;
    font-size: 14px;
    display: flex;
    flex-direction: column;
    gap: 6px;
}

.test-name {
    color: #333;
    font-weight: 600;
    font-size: 16px;
}

.header-actions {
    display: flex;
    gap: 12px;
    flex-shrink: 0;
}

.btn {
    padding: 12px 24px;
    border-radius: 10px;
    font-weight: 600;
    font-size: 14px;
    border: none;
    cursor: pointer;
    transition: all 0.3s ease;
    display: inline-flex;
    align-items: center;
    gap: 8px;
    text-decoration: none;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.btn-primary {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
}

.btn-primary:hover {
    transform: translateY(-2px);
    box-shadow: 0 6px 20px rgba(102, 126, 234, 0.4);
}

.btn-secondary {
    background: white;
    color: #667eea;
    border: 2px solid #667eea;
}

.btn-secondary:hover {
    background: #f8f9ff;
    transform: translateY(-2px);
}

.status-banner {
    padding: 20px 40px;
    display: flex;
    align-items: center;
    gap: 12px;
    font-weight: 600;
    font-size: 16px;
}

.status-banner.success {
    background: linear-gradient(135deg, #10b981 0%, #059669 100%);
    color: white;
}

.status-banner.error {
    background: linear-gradient(135deg, #ef4444 0%, #dc2626 100%);
    color: white;
}

.status-icon {
    font-size: 24px;
    font-weight: 700;
}

.status-text {
    flex: 1;
}

.status-stats {
    opacity: 0.9;
    font-size: 14px;
}

.summary-cards {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
    gap: 24px;
    margin-bottom: 32px;
}

.card {
    background: rgba(255, 255, 255, 0.95);
    backdrop-filter: blur(20px);
    border-radius: 20px;
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.12);
    overflow: hidden;
    transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
    border: 1px solid rgba(255, 255, 255, 0.3);
    position: relative;
}

.card::before {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 4px;
    background: linear-gradient(90deg, #667eea 0%, #764ba2 50%, #f093fb 100%);
    opacity: 0;
    transition: opacity 0.3s;
}

.card:hover {
    transform: translateY(-8px) scale(1.02);
    box-shadow: 0 20px 40px rgba(0, 0, 0, 0.15);
}

.card:hover::before {
    opacity: 1;
}

.card-header {
    padding: 28px 24px;
    border-bottom: 2px solid #f0f0f0;
    background: linear-gradient(135deg, rgba(102, 126, 234, 0.05) 0%, rgba(255, 255, 255, 0.95) 100%);
    position: relative;
}

.card-header::after {
    content: '';
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    height: 2px;
    background: linear-gradient(90deg, #667eea 0%, #764ba2 50%, #f093fb 100%);
    opacity: 0.3;
}

.card-header h2 {
    font-size: 22px;
    font-weight: 800;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
    margin: 0;
    letter-spacing: -0.5px;
    display: flex;
    align-items: center;
    gap: 10px;
}

.card-content {
    padding: 20px;
}

.stat {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 16px 0;
    border-bottom: 1px solid #f0f0f0;
    transition: all 0.2s;
}

.stat:hover {
    background: #f8f9fa;
    margin: 0 -20px;
    padding-left: 20px;
    padding-right: 20px;
    border-radius: 8px;
}

.stat:last-child {
    border-bottom: none;
}

.stat-label {
    color: #666;
    font-size: 14px;
    font-weight: 500;
    display: flex;
    align-items: center;
    gap: 8px;
}

.stat-value {
    font-size: 18px;
    font-weight: 700;
    color: #1a1a1a;
    letter-spacing: -0.3px;
}

.stat-value.success {
    color: #10b981;
    font-weight: 700;
}

.stat-value.error {
    color: #ef4444;
    font-weight: 700;
}

.stat-value.warning {
    color: #f59e0b;
    font-weight: 700;
}

.test-details {
    background: rgba(255, 255, 255, 0.95);
    backdrop-filter: blur(20px);
    border-radius: 24px;
    padding: 48px;
    margin-bottom: 32px;
    box-shadow: 0 20px 60px rgba(0, 0, 0, 0.12);
    border: 1px solid rgba(255, 255, 255, 0.3);
}

.test-details h2 {
    font-size: 32px;
    font-weight: 800;
    margin-bottom: 40px;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
    letter-spacing: -0.8px;
    display: flex;
    align-items: center;
    gap: 12px;
}

.test-details h2::before {
    content: '📋';
    font-size: 32px;
    filter: grayscale(0);
}

.steps-list {
    display: flex;
    flex-direction: column;
    gap: 16px;
}

.step-item {
    border: 2px solid #e5e5e5;
    border-radius: 16px;
    padding: 28px;
    background: rgba(255, 255, 255, 0.9);
    backdrop-filter: blur(10px);
    transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
    margin-bottom: 20px;
    position: relative;
    overflow: hidden;
}

.step-item::before {
    content: '';
    position: absolute;
    left: 0;
    top: 0;
    bottom: 0;
    width: 6px;
    transition: width 0.3s;
}

.step-item:hover {
    box-shadow: 0 12px 32px rgba(0, 0, 0, 0.12);
    transform: translateX(8px) translateY(-2px);
    border-color: rgba(102, 126, 234, 0.3);
}

.step-item:hover::before {
    width: 100%;
    opacity: 0.05;
}

.step-item.success {
    border-left-color: #10b981;
    background: linear-gradient(to right, rgba(16, 185, 129, 0.05) 0%, rgba(255, 255, 255, 0.9) 8%);
}

.step-item.success::before {
    background: linear-gradient(180deg, #10b981 0%, #059669 100%);
}

.step-item.error {
    border-left-color: #ef4444;
    background: linear-gradient(to right, rgba(239, 68, 68, 0.05) 0%, rgba(255, 255, 255, 0.9) 8%);
}

.step-item.error::before {
    background: linear-gradient(180deg, #ef4444 0%, #dc2626 100%);
}

.step-header {
    display: flex;
    align-items: center;
    gap: 16px;
    margin-bottom: 12px;
}

.step-number {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    width: 40px;
    height: 40px;
    border-radius: 12px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 700;
    font-size: 16px;
    box-shadow: 0 4px 12px rgba(102, 126, 234, 0.3);
    flex-shrink: 0;
}

.step-info {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 8px;
}

.step-title {
    display: flex;
    flex-direction: column;
    gap: 4px;
}

.step-action {
    font-weight: 700;
    color: white;
    text-transform: uppercase;
    font-size: 11px;
    letter-spacing: 1px;
    padding: 6px 12px;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    border-radius: 6px;
    display: inline-block;
    width: fit-content;
    box-shadow: 0 2px 4px rgba(102, 126, 234, 0.3);
}

.step-description {
    color: #1a1a1a;
    font-size: 16px;
    font-weight: 500;
    margin-top: 8px;
    line-height: 1.5;
}

.step-details {
    color: #555;
    font-size: 14px;
    margin-top: 8px;
    padding: 8px 12px;
    background: #f8f9fa;
    border-radius: 6px;
    border-left: 3px solid #667eea;
}

.step-details strong {
    color: #333;
    font-weight: 600;
}

.step-details code {
    background: #ffffff;
    padding: 4px 10px;
    border-radius: 6px;
    font-family: 'Monaco', 'Menlo', 'Courier New', monospace;
    font-size: 13px;
    margin-left: 6px;
    border: 1px solid #e5e5e5;
    color: #d63384;
    font-weight: 600;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

.toggle-screenshot {
    margin-top: 12px;
    padding: 8px 16px;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    border: none;
    border-radius: 8px;
    font-weight: 600;
    font-size: 13px;
    cursor: pointer;
    transition: all 0.2s;
    box-shadow: 0 2px 8px rgba(102, 126, 234, 0.3);
    display: inline-block;
    position: relative;
    z-index: 10;
    pointer-events: auto;
}

.toggle-screenshot:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(102, 126, 234, 0.4);
}

.toggle-screenshot:active {
    transform: translateY(0);
}

.screenshot-label {
    font-size: 13px;
    color: #667eea;
    margin-bottom: 12px;
    font-weight: 600;
    display: flex;
    align-items: center;
    gap: 6px;
}

.screenshot-label::before {
    content: "📸";
    font-size: 16px;
}

.step-status {
    padding: 8px 16px;
    border-radius: 8px;
    font-size: 13px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.5px;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
    flex-shrink: 0;
}

.step-item.success .step-status {
    background: linear-gradient(135deg, #10b981 0%, #059669 100%);
    color: white;
}

.step-item.error .step-status {
    background: linear-gradient(135deg, #ef4444 0%, #dc2626 100%);
    color: white;
}

.step-duration {
    color: #666;
    font-size: 12px;
}

.step-error {
    background: #fee2e2;
    border: 1px solid #fecaca;
    border-radius: 4px;
    padding: 12px;
    margin-top: 12px;
    color: #991b1b;
    font-size: 14px;
}

.step-screenshot {
    margin-top: 20px;
    border-radius: 12px;
    overflow: hidden;
    border: 2px solid #e5e5e5;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
    background: #f8f9fa;
    padding: 12px;
}

.step-screenshot img {
    width: 100%;
    height: auto;
    display: block;
    border-radius: 8px;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.visual-diffs {
    background: white;
    border-radius: 8px;
    padding: 32px;
    margin-bottom: 24px;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

.visual-diffs h2 {
    font-size: 24px;
    font-weight: 600;
    margin-bottom: 24px;
    color: #1a1a1a;
}

.diff-item {
    margin-bottom: 32px;
    padding-bottom: 32px;
    border-bottom: 1px solid #e5e5e5;
}

.diff-item:last-child {
    border-bottom: none;
}

.diff-item h3 {
    font-size: 18px;
    font-weight: 600;
    margin-bottom: 16px;
    color: #1a1a1a;
}

.diff-images {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
    gap: 16px;
}

.diff-image {
    border: 1px solid #e5e5e5;
    border-radius: 4px;
    overflow: hidden;
    background: #fafafa;
}

.diff-image h4 {
    padding: 12px;
    background: #f0f0f0;
    font-size: 14px;
    font-weight: 600;
    color: #666;
    border-bottom: 1px solid #e5e5e5;
}

.diff-image img {
    width: 100%;
    height: auto;
    display: block;
}

.accessibility-violations {
    background: white;
    border-radius: 8px;
    padding: 32px;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

.accessibility-violations h2 {
    font-size: 24px;
    font-weight: 600;
    margin-bottom: 24px;
    color: #1a1a1a;
}

.violations-list {
    display: flex;
    flex-direction: column;
    gap: 16px;
}

.violation-item {
    border: 1px solid #e5e5e5;
    border-radius: 6px;
    padding: 16px;
    background: #fafafa;
}

.violation-header {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 12px;
}

.violation-rule {
    font-weight: 600;
    color: #1a1a1a;
    flex: 1;
}

.violation-severity {
    padding: 4px 12px;
    border-radius: 4px;
    font-size: 12px;
    font-weight: 600;
}

.violation-severity.error {
    background: #fee2e2;
    color: #991b1b;
}

.violation-severity.warning {
    background: #fef3c7;
    color: #92400e;
}

.violation-description {
    color: #666;
    font-size: 14px;
    margin-bottom: 8px;
}

.violation-element {
    font-family: 'Monaco', 'Menlo', 'Courier New', monospace;
    font-size: 12px;
    color: #666;
    background: #f0f0f0;
    padding: 8px;
    border-radius: 4px;
    overflow-x: auto;
}

@media (max-width: 768px) {
    .container {
        padding: 16px;
    }

    .summary-cards {
        grid-template-columns: 1fr;
    }

    .diff-images {
        grid-template-columns: 1fr;
    }

    .step-header {
        flex-wrap: wrap;
    }
}
`
}

// getJavaScript returns the JavaScript for the dashboard
func getJavaScript() string {
	return `
// Dashboard interactivity
document.addEventListener('DOMContentLoaded', function() {
    // Add expand/collapse functionality to step items
    const stepItems = document.querySelectorAll('.step-item');
    stepItems.forEach(item => {
        const screenshot = item.querySelector('.step-screenshot');
        if (screenshot) {
            // Hide screenshot initially
            screenshot.style.display = 'none';
            
            // Create toggle button
            const toggleBtn = document.createElement('button');
            toggleBtn.className = 'toggle-screenshot';
            toggleBtn.textContent = '👁️ Show Screenshot';
            toggleBtn.type = 'button'; // Prevent form submission if inside a form
            toggleBtn.style.cursor = 'pointer';
            
            toggleBtn.addEventListener('click', function(e) {
                e.preventDefault();
                e.stopPropagation();
                if (screenshot.style.display === 'none' || screenshot.style.display === '') {
                    screenshot.style.display = 'block';
                    toggleBtn.textContent = '🙈 Hide Screenshot';
                } else {
                    screenshot.style.display = 'none';
                    toggleBtn.textContent = '👁️ Show Screenshot';
                }
            });
            
            // Find step-info or step-header to append button
            const stepInfo = item.querySelector('.step-info');
            const stepHeader = item.querySelector('.step-header');
            if (stepInfo) {
                stepInfo.appendChild(toggleBtn);
            } else if (stepHeader) {
                stepHeader.appendChild(toggleBtn);
            } else {
                // Fallback: insert before screenshot
                screenshot.parentNode.insertBefore(toggleBtn, screenshot);
            }
        }
    });

    // Smooth scroll to errors
    const errorSteps = document.querySelectorAll('.step-item.error');
    if (errorSteps.length > 0) {
        console.log('Found', errorSteps.length, 'failed test steps');
    }

    // Add animations
    const observer = new IntersectionObserver((entries) => {
        entries.forEach(entry => {
            if (entry.isIntersecting) {
                entry.target.style.opacity = '1';
                entry.target.style.transform = 'translateY(0)';
            }
        });
    }, { threshold: 0.1 });

    stepItems.forEach(item => {
        item.style.opacity = '0';
        item.style.transform = 'translateY(20px)';
        item.style.transition = 'opacity 0.5s ease, transform 0.5s ease';
        observer.observe(item);
    });

    console.log('Test report loaded successfully');
});

// Download report function
function downloadReport() {
    const htmlContent = document.documentElement.outerHTML;
    const blob = new Blob([htmlContent], { type: 'text/html' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    const now = new Date();
    const dateStr = now.toISOString().split('T')[0];
    const timeStr = now.toTimeString().split(' ')[0].replace(/:/g, '-');
    a.download = 'test-report-' + dateStr + '-' + timeStr + '.html';
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
}
`
}
