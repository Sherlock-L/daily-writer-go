// 导入配置
import { apiBaseUrl } from './config.js';

// 导入心情和天气选项
import { moodOptions, weatherOptions } from './moodWeather.js';

// 导入自定义弹窗
import customModal from './modal.js';

// DOM加载完成后执行
document.addEventListener('DOMContentLoaded', function() {
    // 获取URL参数中的日记ID
    const urlParams = new URLSearchParams(window.location.search);
    const diaryId = urlParams.get('id');

    if (!diaryId) {
        // 使用自定义弹窗替代alert
        customModal.show({
            title: '提示',
            content: '无效的日记ID',
            confirmText: '确定',
            onConfirm: function() {
                window.location.href = 'list.html';
            }
        });
        return;
    }

    // 返回列表按钮事件
    document.getElementById('back-to-list').addEventListener('click', function() {
        window.location.href = 'list.html';
    });

    // 下载按钮事件
    document.getElementById('download-btn').addEventListener('click', function() {
        downloadDiaryAsImage();
    });

    // 删除按钮事件 - 使用自定义弹窗
    document.getElementById('delete-btn').addEventListener('click', function() {
        customModal.show({
            title: '焚稿为星',
            content: '确定要将这篇日记焚稿为星吗？',
            confirmText: '确认焚稿',
            cancelText: '取消', // 添加取消按钮文本
            onConfirm: function() {
                deleteDiary(diaryId);
            },
            onCancel: function() {
                customModal.hide(); // 关闭弹窗
            }
        });
    });

    // 加载日记详情
    loadDiaryDetail(diaryId);
});

// 加载日记详情
async function loadDiaryDetail(id) {
    const diaryTitleElement = document.getElementById('diary-title');
    const diaryDateElement = document.getElementById('diary-date');
    const diaryMoodWeatherElement = document.getElementById('diary-mood-weather');
    const diaryContentElement = document.getElementById('diary-content');
    const loadingElement = document.getElementById('loading');
    const errorElement = document.getElementById('error');

    // 显示加载状态
    loadingElement.style.display = 'block';
    errorElement.style.display = 'none';

    try {
        const response = await fetch(`${apiBaseUrl}/diary/${id}`);

        if (!response.ok) {
            throw new Error('加载失败: ' + response.statusText);
        }

        const res = await response.json();
        const diary = res.data;

        // 获取心情和天气对应的图标
        const moodIcon = moodOptions.find(m => m.name === diary.mood)?.icon || '😐';
        const weatherIcon = weatherOptions.find(w => w.name === diary.weather)?.icon || '🌤️';

        // 显示日记详情
        diaryTitleElement.textContent = diary.title;
        diaryDateElement.textContent = new Date(diary.create_time).toLocaleDateString();
        diaryMoodWeatherElement.innerHTML = `${moodIcon} ${diary.mood} <span style="margin: 0 15px;"></span>${weatherIcon} ${diary.weather}`;
        diaryContentElement.textContent = diary.content;
    } catch (error) {
        console.error('加载日记详情出错:', error);
        errorElement.textContent = '加载失败: ' + error.message;
        errorElement.style.display = 'block';
    } finally {
        // 隐藏加载状态
        loadingElement.style.display = 'none';
    }
}

// 下载日记为图片
function downloadDiaryAsImage() {
    // 检查日记内容是否已加载
    const diaryContent = document.getElementById('diary-content').textContent;
    if (!diaryContent) {
        customModal.show({
            title: '提示',
            content: '日记内容尚未加载完成，请稍候再试',
            confirmText: '确定'
        });
        return;
    }

    // 创建一个临时的canvas元素
    const canvas = document.createElement('canvas');
    const ctx = canvas.getContext('2d');
    
    // 设置更合适的canvas尺寸 - 固定宽度，根据内容计算高度
    const canvasWidth = 800; // 固定宽度
    const padding = 50; // 增加内边距
    const contentWidth = canvasWidth - (padding * 2);
    
    // 设置高质量渲染
    const scale = 2; // 提高分辨率
    canvas.width = canvasWidth * scale;
    canvas.height = 1000 * scale; // 临时高度，后面会调整
    ctx.scale(scale, scale);
    
    // 预设字体以确保正确测量 - 使用系统字体作为备选
    ctx.font = 'bold 20px "Long Cang", "SimSun", "Microsoft YaHei", serif';
    
    // 预计算内容高度
    const titleLines = wrapTextAdvanced(ctx, document.getElementById('diary-title').textContent, contentWidth);
    
    // 设置内容字体后再计算内容行数
    ctx.font = 'bold 20px "Long Cang", "SimSun", "Microsoft YaHei", serif';
    const contentLines = wrapTextAdvanced(ctx, diaryContent, contentWidth);
    
    // 计算总高度
    const titleHeight = titleLines.length * 40;
    const headerHeight = 140; // 日期和心情天气区域
    const contentHeight = contentLines.length * 35; // 增加行高
    const totalHeight = headerHeight + titleHeight + contentHeight + 150; // 额外边距
    
    // 重新设置正确的canvas高度
    canvas.height = totalHeight * scale;
    ctx.scale(scale, scale); // 重新应用缩放
    
    // 绘制背景
    ctx.fillStyle = '#f7f3e9'; // 复古纸张颜色
    ctx.fillRect(0, 0, canvasWidth, totalHeight);
    
    // 添加纸张纹理
    ctx.fillStyle = 'rgba(200, 180, 150, 0.03)';
    for (let i = 0; i < canvasWidth; i += 20) {
        for (let j = 0; j < totalHeight; j += 20) {
            ctx.fillRect(i, j, 10, 10);
        }
    }
    
    let currentY = padding + 30; // 从顶部开始
    
    // 绘制标题
    ctx.font = 'bold 32px "Long Cang", "SimSun", "Microsoft YaHei", serif';
    ctx.fillStyle = '#2c3e50';
    ctx.textAlign = 'left';
    ctx.textBaseline = 'top';
    
    titleLines.forEach(line => {
        ctx.fillText(line, padding, currentY);
        currentY += 40;
    });
    
    currentY += 25; // 标题后间距
    
    // 绘制日期
    ctx.font = 'bold 20px "Long Cang", "SimSun", "Microsoft YaHei", serif';
    ctx.fillStyle = '#7f8c8d';
    const date = document.getElementById('diary-date').textContent;
    ctx.fillText(date, padding, currentY);
    currentY += 35;
    
    // 绘制心情和天气
    const moodWeather = document.getElementById('diary-mood-weather').textContent;
    ctx.fillText(moodWeather, padding, currentY);
    currentY += 60; // 心情天气后间距
    
    // 绘制内容
    ctx.font = 'bold 20px "Long Cang", "SimSun", "Microsoft YaHei", serif';
    ctx.fillStyle = '#34495e';
    
    console.log(`总共 ${contentLines.length} 行内容`); // 调试信息
    
    contentLines.forEach((line, index) => {
        if (line.trim() === '') {
            // 空行处理
            currentY += 35;
        } else {
            ctx.fillText(line, padding, currentY);
            currentY += 35; // 行高
        }
    });
    
    // 将canvas转换为图片并下载
    canvas.toBlob(blob => {
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `${document.getElementById('diary-title').textContent || '未命名日记'}.png`;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        URL.revokeObjectURL(url);
        
        // 显示下载成功提示
        customModal.show({
            title: '纸墨珍藏',
            content: '日记已成功保存为图片！',
            confirmText: '确定'
        });
    });
}

// 增强的文本换行处理函数 - 适用于中文和回车换行
function wrapTextAdvanced(ctx, text, maxWidth) {
    if (!text) return [];
    
    const lines = [];
    // 按自然换行符分割段落 - 支持不同类型的换行符
    const paragraphs = text.split(/\r?\n/);

    
    console.log(`输入文本有 ${paragraphs.length} 个段落`); // 调试信息
    
    paragraphs.forEach((paragraph, paragraphIndex) => {
        console.log(`段落 ${paragraphIndex + 1}: "${paragraph}"`); // 调试信息
        
        // 如果是空段落，添加空行
        if (paragraph.trim() === '') {
            lines.push('');
            return;
        }
        
        let currentLine = '';
        
        // 逐字符处理，确保精确控制宽度
        for (let i = 0; i < paragraph.length; i++) {
            const char = paragraph[i];
            const testLine = currentLine + char;
            const metrics = ctx.measureText(testLine);
            
            // 如果超出宽度且当前行不为空，换行
            if (metrics.width > maxWidth && currentLine.length > 0) {
                lines.push(currentLine);
                currentLine = char;
            } else {
                currentLine = testLine;
            }
        }
        
        // 添加段落的最后一行
        if (currentLine.length > 0) {
            lines.push(currentLine);
        }
    });
    
    console.log(`最终生成 ${lines.length} 行文本`); // 调试信息
    return lines;
}

// 删除日记
async function deleteDiary(id) {
    const loadingElement = document.getElementById('loading');
    const errorElement = document.getElementById('error');

    // 显示加载状态
    loadingElement.style.display = 'block';
    errorElement.style.display = 'none';

    try {
        const response = await fetch(`${apiBaseUrl}/diary/${id}`, {
            method: 'DELETE'
        });

        if (!response.ok) {
            throw new Error('焚稿失败: ' + response.statusText);
        }

        // 使用自定义弹窗显示成功消息
        customModal.show({
            title: '焚稿成功',
            content: '日记已成功焚稿为星！2秒后自动返回...',
            confirmText: '立即返回',
            onConfirm: function() {
                window.location.href = 'list.html';
            }
        });
        
        // 倒计时功能实现
        let seconds = 2;
        const countdownElement = document.getElementById('countdown');
        const countdownInterval = setInterval(function() {
            seconds--;
            if (countdownElement) {
                countdownElement.textContent = seconds;
            }
            
            if (seconds <= 0) {
                clearInterval(countdownInterval);
                window.location.href = 'list.html';
            }
        }, 1000);
    } catch (error) {
        console.error('删除日记出错:', error);
        errorElement.textContent = '焚稿失败: ' + error.message;
        errorElement.style.display = 'block';
    } finally {
        // 隐藏加载状态
        loadingElement.style.display = 'none';
    }
}