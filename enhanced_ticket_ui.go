case "ticket":
    if contentMap, ok := content.(bson.M); ok {
        // استخراج اطلاعات
        ticketTitle := ""
        if titleMap, ok := contentMap["title"].(bson.M); ok {
            if title, ok := titleMap[lang].(string); ok && title != "" {
                ticketTitle = title
            }
        }

        purchaseLinkForJS := ""
        if pl, ok := contentMap["purchaseLink"].(string); ok {
            purchaseLinkForJS = pl
        }

        // شروع container اصلی با طراحی مدرن
        html.WriteString(`<div style="background: linear-gradient(145deg, #667eea 0%, #764ba2 100%); padding: 2px; border-radius: 24px; margin: 40px 0; box-shadow: 0 20px 60px rgba(102, 126, 234, 0.4), 0 0 0 1px rgba(255,255,255,0.1); position: relative; overflow: hidden;">`)

        // Animated background effect
        html.WriteString(`
        <div style="position: absolute; top: 0; left: 0; width: 100%; height: 100%; background: linear-gradient(45deg, transparent 30%, rgba(255,255,255,0.1) 50%, transparent 70%); animation: shimmer 3s infinite;"></div>
        `)

        // Inner container
        html.WriteString(`<div style="background: linear-gradient(135deg, #f8f9ff 0%, #e8eeff 100%); border-radius: 22px; padding: 35px; position: relative; backdrop-filter: blur(10px);">`)

        // CSS استایل‌های پیشرفته
        html.WriteString(`
        <style>
        @keyframes shimmer {
            0% { transform: translateX(-100%) rotate(45deg); }
            100% { transform: translateX(200%) rotate(45deg); }
        }

        @keyframes float {
            0%, 100% { transform: translateY(0px); }
            50% { transform: translateY(-10px); }
        }

        @keyframes pulse {
            0%, 100% { transform: scale(1); }
            50% { transform: scale(1.05); }
        }

        @keyframes fadeIn {
            from { opacity: 0; transform: translateY(20px); }
            to { opacity: 1; transform: translateY(0); }
        }

        .ticket-main-container {
            animation: fadeIn 0.6s ease-out;
        }

        .ticket-checkbox-wrapper {
            position: absolute;
            top: 12px;
            right: 12px;
            z-index: 10;
        }

        .ticket-checkbox {
            display: none;
        }

        .ticket-checkbox-label {
            display: block;
            width: 32px;
            height: 32px;
            background: linear-gradient(135deg, #ffffff, #f0f0f0);
            border: 3px solid #667eea;
            border-radius: 50%;
            cursor: pointer;
            transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
            position: relative;
            box-shadow: 0 4px 12px rgba(102, 126, 234, 0.2), inset 0 1px 2px rgba(255,255,255,0.8);
        }

        .ticket-checkbox-label:hover {
            transform: scale(1.1) rotate(5deg);
            box-shadow: 0 6px 20px rgba(102, 126, 234, 0.4);
        }

        .ticket-checkbox:checked + .ticket-checkbox-label {
            background: linear-gradient(135deg, #667eea, #764ba2);
            border-color: #764ba2;
            transform: scale(1.1);
            animation: pulse 0.6s ease-in-out;
        }

        .ticket-checkbox:checked + .ticket-checkbox-label:after {
            content: '✓';
            position: absolute;
            top: 50%;
            left: 50%;
            transform: translate(-50%, -50%) scale(1);
            color: white;
            font-size: 20px;
            font-weight: bold;
            animation: fadeIn 0.3s ease-out;
        }

        .ticket-card {
            transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
            cursor: pointer;
            position: relative;
        }

        .ticket-card:hover {
            transform: translateY(-5px) scale(1.02);
        }

        .ticket-card-content {
            background: linear-gradient(135deg, #fff9e6 0%, #ffe9b3 100%);
            padding: 20px 15px;
            border-radius: 16px;
            text-align: center;
            border: 3px solid transparent;
            transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
            box-shadow: 0 4px 15px rgba(0,0,0,0.08);
            position: relative;
            overflow: hidden;
        }

        .ticket-card-content:before {
            content: '';
            position: absolute;
            top: 0;
            left: -100%;
            width: 100%;
            height: 100%;
            background: linear-gradient(90deg, transparent, rgba(255,255,255,0.4), transparent);
            transition: left 0.5s;
        }

        .ticket-card:hover .ticket-card-content:before {
            left: 100%;
        }

        .ticket-checkbox:checked ~ .ticket-card-content {
            border: 3px solid #667eea;
            box-shadow: 0 8px 25px rgba(102, 126, 234, 0.3), inset 0 0 20px rgba(102, 126, 234, 0.1);
            background: linear-gradient(135deg, #f0f4ff 0%, #e0e9ff 100%);
        }

        .info-box {
            background: white;
            padding: 16px;
            border-radius: 14px;
            text-align: center;
            box-shadow: 0 4px 15px rgba(0,0,0,0.06);
            transition: all 0.3s ease;
            border: 1px solid rgba(102, 126, 234, 0.1);
        }

        .info-box:hover {
            transform: translateY(-3px);
            box-shadow: 0 8px 25px rgba(102, 126, 234, 0.15);
            border-color: rgba(102, 126, 234, 0.3);
        }

        .section-card {
            background: white;
            padding: 20px;
            border-radius: 16px;
            box-shadow: 0 4px 20px rgba(0,0,0,0.06);
            transition: all 0.3s ease;
            border: 1px solid rgba(102, 126, 234, 0.1);
        }

        .section-card:hover {
            box-shadow: 0 8px 30px rgba(102, 126, 234, 0.15);
        }

        .whatsapp-btn {
            display: inline-block;
            background: linear-gradient(135deg, #25D366 0%, #128C7E 100%);
            color: white;
            padding: 18px 45px;
            border: none;
            border-radius: 60px;
            font-weight: bold;
            font-size: 18px;
            box-shadow: 0 6px 25px rgba(37, 211, 102, 0.4);
            cursor: pointer;
            transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
            position: relative;
            overflow: hidden;
        }

        .whatsapp-btn:before {
            content: '';
            position: absolute;
            top: 50%;
            left: 50%;
            width: 0;
            height: 0;
            border-radius: 50%;
            background: rgba(255,255,255,0.3);
            transform: translate(-50%, -50%);
            transition: width 0.6s, height 0.6s;
        }

        .whatsapp-btn:hover:before {
            width: 300px;
            height: 300px;
        }

        .whatsapp-btn:hover {
            transform: translateY(-5px) scale(1.05);
            box-shadow: 0 10px 35px rgba(37, 211, 102, 0.5);
        }

        .whatsapp-btn:active {
            transform: translateY(-2px) scale(1.02);
        }

        .title-section {
            background: linear-gradient(135deg, #667eea, #764ba2);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            background-clip: text;
            font-size: 28px;
            font-weight: 800;
            text-align: center;
            margin-bottom: 25px;
            text-shadow: 0 2px 10px rgba(102, 126, 234, 0.2);
            animation: float 3s ease-in-out infinite;
        }

        .purchase-link-box {
            background: linear-gradient(135deg, #fff8e6 0%, #ffe9b3 100%);
            padding: 20px;
            border-radius: 16px;
            margin-bottom: 25px;
            border: 2px solid #ffa726;
            box-shadow: 0 6px 20px rgba(255, 167, 38, 0.2);
            transition: all 0.3s ease;
        }

        .purchase-link-box:hover {
            transform: scale(1.02);
            box-shadow: 0 10px 30px rgba(255, 167, 38, 0.3);
        }

        .purchase-btn {
            display: inline-block;
            background: linear-gradient(135deg, #ff9800, #f57c00);
            color: white;
            padding: 12px 30px;
            border-radius: 30px;
            text-decoration: none;
            font-weight: bold;
            font-size: 15px;
            box-shadow: 0 4px 15px rgba(255, 152, 0, 0.3);
            transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
            position: relative;
            overflow: hidden;
        }

        .purchase-btn:before {
            content: '';
            position: absolute;
            top: 0;
            left: -100%;
            width: 100%;
            height: 100%;
            background: linear-gradient(90deg, transparent, rgba(255,255,255,0.3), transparent);
            transition: left 0.5s;
        }

        .purchase-btn:hover:before {
            left: 100%;
        }

        .purchase-btn:hover {
            transform: translateY(-3px) scale(1.05);
            box-shadow: 0 8px 25px rgba(255, 152, 0, 0.5);
        }

        @media (max-width: 768px) {
            .ticket-checkbox-label {
                width: 28px;
                height: 28px;
                border-width: 2px;
            }

            .ticket-checkbox:checked + .ticket-checkbox-label:after {
                font-size: 18px;
            }

            .title-section {
                font-size: 22px;
            }

            .whatsapp-btn {
                padding: 15px 35px;
                font-size: 16px;
            }
        }
        </style>
        `)

        // عنوان با استایل زیبا
        if ticketTitle != "" {
            html.WriteString(fmt.Sprintf(`<div class="title-section">🎫 %s</div>`, ticketTitle))
        }

        // نوع بلیط و رده سنی
        infoBoxes := ""
        if ticketType, ok := contentMap["ticketType"].(string); ok && ticketType != "" {
            infoBoxes += fmt.Sprintf(`<div class="info-box"><div style="font-size: 24px; margin-bottom: 5px;">🎭</div><strong style="color: #667eea;">نوع:</strong><br><span style="font-size: 15px; color: #333;">%s</span></div>`, ticketType)
        }
        if ageLimit, ok := contentMap["ageLimit"].(string); ok && ageLimit != "" {
            infoBoxes += fmt.Sprintf(`<div class="info-box"><div style="font-size: 24px; margin-bottom: 5px;">👶</div><strong style="color: #667eea;">رده سنی:</strong><br><span style="font-size: 15px; color: #333;">%s</span></div>`, ageLimit)
        }
        if infoBoxes != "" {
            html.WriteString(`<div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 15px; margin-bottom: 25px;">`)
            html.WriteString(infoBoxes)
            html.WriteString(`</div>`)
        }

        // سالن
        if venueMap, ok := contentMap["venue"].(bson.M); ok {
            if venue, ok := venueMap[lang].(string); ok && venue != "" {
                html.WriteString(fmt.Sprintf(`<div class="info-box" style="margin-bottom: 20px;"><div style="font-size: 24px; margin-bottom: 5px;">📍</div><strong style="color: #667eea; font-size: 16px;">سالن:</strong><br><span style="font-size: 16px; color: #333;">%s</span></div>`, venue))
            }
        }

        // لینک فروشنده اصلی
        if purchaseLink, ok := contentMap["purchaseLink"].(string); ok && purchaseLink != "" {
            html.WriteString(fmt.Sprintf(`<div class="purchase-link-box">
                <div style="text-align: center; margin-bottom: 12px;">
                    <div style="font-size: 28px; margin-bottom: 8px;">🏪</div>
                    <div style="color: #e65100; font-weight: bold; font-size: 16px;">فروشنده اصلی</div>
                </div>
                <div style="text-align: center;">
                    <a href="%s" target="_blank" rel="noopener noreferrer" class="purchase-btn">
                        <span style="position: relative; z-index: 1;">🛒 خرید مستقیم از فروشنده</span>
                    </a>
                </div>
            </div>`, purchaseLink))
        }

        // قیمت‌ها با چک‌باکس زیبا
        if pricesInterface, ok := contentMap["prices"]; ok {
            var prices []bson.M

            switch v := pricesInterface.(type) {
            case primitive.A:
                for _, item := range v {
                    if price, ok := item.(bson.M); ok {
                        prices = append(prices, price)
                    }
                }
            case []interface{}:
                for _, item := range v {
                    if price, ok := item.(bson.M); ok {
                        prices = append(prices, price)
                    }
                }
            }

            if len(prices) > 0 {
                html.WriteString(`<div class="section-card" style="margin: 25px 0;">`)
                html.WriteString(`<div style="text-align: center; margin-bottom: 20px;">
                    <div style="font-size: 32px; margin-bottom: 8px;">💰</div>
                    <h4 style="color: #667eea; font-size: 20px; font-weight: 700; margin: 0;">قیمت بلیط‌ها</h4>
                    <p style="color: #666; font-size: 14px; margin-top: 8px;">برای سفارش، بلیط‌های مورد نظر را انتخاب کنید</p>
                </div>`)
                html.WriteString(`<div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 15px;">`)

                for idx, price := range prices {
                    category := ""
                    if cat, ok := price["category"].(string); ok {
                        category = cat
                    }

                    amount := ""
                    if amt, ok := price["amount"].(string); ok {
                        amount = amt
                    }

                    currency := "AED"
                    if curr, ok := price["currency"].(string); ok {
                        currency = curr
                    }

                    currencyText := map[string]string{
                        "AED": "درهم",
                        "USD": "دلار",
                        "IRR": "تومان",
                    }
                    currText := currencyText[currency]
                    if currText == "" {
                        currText = currency
                    }

                    checkboxId := fmt.Sprintf("ticket-cb-%d", idx)

                    html.WriteString(fmt.Sprintf(`
                    <label for="%s" class="ticket-card" style="display: block; position: relative; cursor: pointer;">
                        <div class="ticket-checkbox-wrapper">
                            <input type="checkbox"
                                   id="%s"
                                   class="ticket-checkbox"
                                   data-category="%s"
                                   data-amount="%s"
                                   data-currency="%s">
                            <label for="%s" class="ticket-checkbox-label"></label>
                        </div>
                        <div class="ticket-card-content">
                            <div style="font-weight: 700; color: #764ba2; margin-bottom: 10px; font-size: 16px;">%s</div>
                            <div style="font-size: 22px; font-weight: 800; background: linear-gradient(135deg, #f57c00, #ff9800); -webkit-background-clip: text; -webkit-text-fill-color: transparent; background-clip: text;">%s %s</div>
                        </div>
                    </label>
                    `, checkboxId, checkboxId, category, amount, currText, checkboxId, category, amount, currText))
                }

                html.WriteString(`</div></div>`)
            }
        }

        // برگزارکنندگان
        if performersInterface, ok := contentMap["performers"]; ok {
            var performers []bson.M

            switch v := performersInterface.(type) {
            case primitive.A:
                for _, item := range v {
                    if performer, ok := item.(bson.M); ok {
                        performers = append(performers, performer)
                    }
                }
            case []interface{}:
                for _, item := range v {
                    if performer, ok := item.(bson.M); ok {
                        performers = append(performers, performer)
                    }
                }
            }

            if len(performers) > 0 {
                html.WriteString(`<div class="section-card" style="margin: 25px 0; background: linear-gradient(135deg, #f5f7ff 0%, #e8ecff 100%);">`)
                html.WriteString(`<div style="text-align: center; margin-bottom: 15px;">
                    <div style="font-size: 32px; margin-bottom: 8px;">🎭</div>
                    <h4 style="color: #667eea; font-size: 18px; font-weight: 700; margin: 0;">برگزارکننده و اجراکنندگان</h4>
                </div>`)

                for _, performer := range performers {
                    perfType := ""
                    if pt, ok := performer["type"].(string); ok {
                        perfType = pt
                    }

                    perfName := ""
                    if nameMap, ok := performer["name"].(bson.M); ok {
                        if name, ok := nameMap[lang].(string); ok {
                            perfName = name
                        }
                    }

                    if perfName != "" {
                        html.WriteString(fmt.Sprintf(`<div style="background: white; padding: 14px 20px; border-radius: 12px; margin-bottom: 10px; font-size: 15px; text-align: center; box-shadow: 0 2px 10px rgba(102, 126, 234, 0.1); border: 1px solid rgba(102, 126, 234, 0.15);"><strong style="color: #667eea;">%s:</strong> <span style="color: #333;">%s</span></div>`, perfType, perfName))
                    }
                }

                html.WriteString(`</div>`)
            }
        }

        // توضیحات
        descKey := "description"
        if descMap, ok := contentMap[descKey].(bson.M); ok {
            if desc, ok := descMap[lang].(string); ok && desc != "" {
                html.WriteString(fmt.Sprintf(`<div class="section-card" style="margin-top: 25px; line-height: 1.8;">
                    <div style="text-align: center; margin-bottom: 15px;">
                        <div style="font-size: 32px; margin-bottom: 8px;">📝</div>
                        <h4 style="color: #667eea; font-size: 18px; font-weight: 700; margin: 0;">اطلاعات تکمیلی</h4>
                    </div>
                    <p style="text-align: justify; color: #555; font-size: 15px; line-height: 1.9;">%s</p>
                </div>`, desc))
            }
        }

        // دکمه واتساپ
        html.WriteString(fmt.Sprintf(`
            <div style="text-align: center; margin-top: 35px;">
                <button onclick="sendToWhatsApp('%s', '%s')" class="whatsapp-btn">
                    <span style="position: relative; z-index: 1; display: flex; align-items: center; justify-content: center; gap: 8px;">
                        <span style="font-size: 24px;">📱</span>
                        <span>سفارش از طریق واتساپ</span>
                    </span>
                </button>
            </div>
            <script>
            function sendToWhatsApp(ticketTitle, purchaseLink) {
                const checkboxes = document.querySelectorAll('.ticket-checkbox:checked');
                if (checkboxes.length === 0) {
                    alert('⚠️ لطفاً حداقل یک بلیط انتخاب کنید');
                    return;
                }

                let message = '🎫 سفارش بلیط: ' + ticketTitle + '%%0A%%0A';
                message += '📋 بلیط‌های انتخابی:%%0A';

                checkboxes.forEach((cb, idx) => {
                    message += '  ' + (idx + 1) + '. ' + cb.dataset.category + ': ' + cb.dataset.amount + ' ' + cb.dataset.currency + '%%0A';
                });

                message += '%%0A🏪 لینک فروشنده اصلی:%%0A' + purchaseLink;
                message += '%%0A%%0A📧 ایمیل سایت دبی راهنما:%%0Ainfo@dubairahnama.net';

                const url = 'https://wa.me/971561697819?text=' + message;
                window.open(url, '_blank');
            }
            </script>
        `, ticketTitle, purchaseLinkForJS))

        // بستن containerها
        html.WriteString(`</div></div>`)
    }
