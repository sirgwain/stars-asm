void DrawMineSurvey(HDC hdc, RECT *prc) {
    PLANET     pl;
    HBRUSH     hbrSav;
    int32_t    l2;
    COLORREF   crFore;
    int16_t    c2;
    int32_t    rgl[3];
    int16_t    c;
    int16_t    i;
    FLEET     *lpfl;
    COLORREF   crBack;
    HDC        hdcMem;
    int16_t    bkMode;
    char      *psz;
    int16_t    cch;
    RECT       rcGauge;
    char       szT[80];
    GrobjClass grobj;
    int32_t    l;
    RECT       rc;
    int32_t    cMass;
    int16_t    yTop;
    int16_t    xLeft;
    int32_t    cShip;
    int16_t    iOffset;
    ORDER     *lpord;
    char       szWP[30];
    char      *pszT;
    THING     *lpth;
    int32_t    pctDecay;
    int16_t    ibmp;
    int32_t    lDecay;
    int16_t    iplrbmp;
    THING     *lpthDest;
    int16_t    fCanTerraform;
    int16_t    rgMin[3];
    int16_t    xL;
    int16_t    dyRow;
    int16_t    iMax;
    int16_t    yBot;
    int16_t    fShortLabels;
    int16_t    cNum;
    int16_t    dy;
    PLAYER     plrSav;
    int16_t    iMin;
    int16_t    xEnd;
    int16_t    yCur;
    int16_t    dxBar;
    int16_t    dxNum;
    int16_t    xR;
    int16_t    dxRLabels;
    int16_t    iCur;
    int16_t    rgCost[3];
    int16_t    rgMax[3];
    int16_t    dxLabels;
    int16_t    dx;
    int16_t    xBeg;
    int16_t    dNum;
    HBITMAP    hbmpSav;
    COLORREF   crBkSav;
    COLORREF   crTextSav;
    int16_t    dBest;
    POINT16    pt;
    int16_t    iT;
    int32_t    rglT[3];
    int16_t    ifl;
    int32_t    cMines;
    int16_t    iPass;
    HDC        hdcMem_2201;
    uint16_t   t_merge_1d8c_0001;
    int16_t    t_merge_3357_0001;

    hdcMem = CreateCompatibleDC(hdc);
    crBack = SetBkColor(hdc, crButtonFace);
    crFore = SetTextColor(hdc, 0xffff);
    bkMode = SetBkMode(hdc, OPAQUE);
    grobj = sel.scan.grobj;
    if (grobj == grobjOther) {
        if ((sel.scan.grobjFull & grobjPlanet) != 0) {
            grobj = grobjPlanet;
        } else if ((sel.scan.grobjFull & grobjFleet) != 0) {
            grobj = grobjFleet;
        } else if ((sel.scan.grobjFull & grobjThing) != 0) {
            grobj = grobjThing;
        } else {
            grobj = grobjNone;
        }
    }
    switch (grobj) {
    case grobjFleet:
        cMass = 0;
        if (sel.scan.ifl == -1)
            break;
        xLeft = prc->left + 6;
        yTop = prc->top + 6;
        hbrSav = SelectObject(hdc, hbrButtonShadow);
        PatBlt(hdc, xLeft, yTop, 70, 2, PATCOPY);
        PatBlt(hdc, xLeft, yTop + 2, 2, 68, PATCOPY);
        PatBlt(hdc, xLeft + 16, yTop + 68, 2, 38, PATCOPY);
        hbrSav = SelectObject(hdc, hbrButtonHilite);
        PatBlt(hdc, xLeft + 2, yTop + 68, 15, 1, PATCOPY);
        PatBlt(hdc, xLeft + 1, yTop + 69, 15, 1, PATCOPY);
        PatBlt(hdc, xLeft + 52, yTop + 68, 18, 2, PATCOPY);
        PatBlt(hdc, xLeft + 68, yTop + 2, 2, 66, PATCOPY);
        PatBlt(hdc, xLeft + 69, yTop + 1, 1, 1, PATCOPY);
        PatBlt(hdc, xLeft + 17, yTop + 104, 37, 2, PATCOPY);
        PatBlt(hdc, xLeft + 16, yTop + 105, 1, 1, PATCOPY);
        PatBlt(hdc, xLeft + 52, yTop + 70, 2, 34, PATCOPY);
        PatBlt(hdc, xLeft + 2, yTop + 2, 66, 66, BLACKNESS);
        PatBlt(hdc, xLeft + 18, yTop + 68, 34, 36, BLACKNESS);
        SelectObject(hdc, hbrSav);
        lpfl = rglpfl[sel.scan.ifl];
        DrawFleetBitmap(lpfl, hdc, xLeft + 2, yTop + 2, FALSE, -1, 0, FALSE, -1, 0);
        iOffset = rgplr[lpfl->iplr].iPlrBmp;
        SelectPalette(hdc, vhpal, FALSE);
        RealizePalette(hdc);
        DibBlt(hdc, xLeft + 19, yTop + 71, 32, 32, hdibRaces, (iOffset & 7) * 0x20, (3 - (iOffset >> 3)) * 0x20, 32, 32, 13369376);
        SetTextColor(hdc, crButtonText);
        SetBkColor(hdc, crButtonFace);
        SelectObject(hdc, rghfontArial8[1]);
        cShip = 0;
        for (i = 0; i < 16; i++) {
            cShip += lpfl->rgcsh[i];
        }
        CchGetString(idsShipCountLd, szT);
        c = _wsprintf(szWork, szT, cShip);
        TextOut(hdc, prc->left + 86, yTop, szWork, c);
        yTop += dyArial8 + 2;
        if (lpfl->det == detAll || lpfl->det == detMore) {
            cMass = WtFromLpfl(lpfl);
            c = CchGetString(idsFuel2, szT);
            l = GetTextExtent(hdc, szT, c);
            c2 = CchGetString(idsCargo, szWork);
            l2 = GetTextExtent(hdc, szWork, c2);
            if (l2 > l) {
                l = l2;
            }
            SetRect(&rcGauge, prc->left + 90 + LOWORD(l), yTop, prc->right - 4, yTop + dyArial8);
            if (rcGauge.left < rcGauge.right) {
                TextOut(hdc, prc->left + 86, yTop, szT, c);
                yTop += dyArial8 + 2;
                TextOut(hdc, prc->left + 86, yTop, szWork, c2);
                DrawFleetGauge(hdc, &rcGauge, lpfl, 4);
                OffsetRc(&rcGauge, 0, dyArial8 + 4);
                DrawFleetGauge(hdc, &rcGauge, lpfl, 5);
                yTop += dyArial8 + 2;
            }
        } else {
            cMass = lpfl->wtFleet;
        }
        c = CchGetString(gd.fSmallTileMode == 0 ? idsFleetMassLdkt : idsMassLdkt, szT);
        c = _wsprintf(szWork, szT, cMass);
        TextOut(hdc, prc->left + 86, yTop, szWork, c);
        yTop += dyArial8 + 2;
        if (lpfl->det == detAll) {
            lpord = lpfl->lpplord->rgord;
            if (lpfl->cord > 1) {
                lpord++;
            }
            CchGetString(gd.fSmallTileMode == 0 ? idsWaypointS : idsWpS, szWP);
            if (lpfl->cord == 1) {
                c = _wsprintf(szT, szWP, PszGetCompressedString(idsNone));
            } else {
                c = _wsprintf(szT, szWP, PszGetLocName(lpord->grobj, lpord->id, lpord->pt.x, lpord->pt.y));
            }
            TextOut(hdc, prc->left + 86, yTop, szT, c);
            yTop += dyArial8 + 2;
            CchGetString(gd.fSmallTileMode == 0 ? idsWaypointTaskS : idsTaskS, szT);
            c = _wsprintf(szWork, szT, PszGetCompressedString(lpord->grTask + 99));
            TextOut(hdc, prc->left + 86, yTop, szWork, c);
            yTop += dyArial8 + 2;
            if (lpfl->cord <= 1) {
                c = CchGetString(gd.fSmallTileMode == 0 ? idsWarpSpeedStopped : idsWarpStopped, szWork);
            } else if (lpord->iWarp == 11) {
                c = CchGetString(idsUseStargate, szWork);
            } else {
                CchGetString(gd.fSmallTileMode == 0 ? idsWarpSpeedD : idsWarpD, szT);
                c = _wsprintf(szWork, szT, lpord->iWarp);
            }
            TextOut(hdc, prc->left + 86, yTop, szWork, c);
            yTop += dyArial8 + 2;
            l = CMineSweepFromLpfl(lpfl);
            if (l <= 0)
                break;
            pszT = PszGetCompressedString(idsFleetCanDestroyLdMinesPerYear);
            c = _wsprintf(szWork, pszT, l);
            TextOut(hdc, prc->left + 86, yTop, szWork, c);
            yTop += dyArial8 + 2;
            break;
        }
        if (lpfl->fdirValid == 0)
            break;
        if (lpfl->iwarpFlt != 0) {
            CchGetString(gd.fSmallTileMode == 0 ? idsWarpSpeedD : idsWarpD, szT);
            c = _wsprintf(szWork, szT, lpfl->iwarpFlt);
        } else {
            c = CchGetString(gd.fSmallTileMode == 0 ? idsWarpSpeedStopped : idsWarpStopped, szWork);
        }
        TextOut(hdc, prc->left + 86, yTop, szWork, c);
        yTop += dyArial8 + 2;
        break;
    case grobjThing:
        if (sel.scan.ith == -1)
            break;
        lpth = lpThings + sel.scan.ith;
        iplrbmp = rgplr[lpth->iplr].iPlrBmp;
        xLeft = prc->left + 6;
        yTop = prc->top + 6;
        hbrSav = SelectObject(hdc, hbrButtonShadow);
        PatBlt(hdc, xLeft, yTop, 70, 2, PATCOPY);
        PatBlt(hdc, xLeft, yTop + 2, 2, 68, PATCOPY);
        switch (lpth->ith) {
        case ithMinefield:
            ibmp = lpth->thm.iType;
            break;
        case ithMineralPacket:
            ibmp = (lpth->thp.iWarp != 0) + 3;
            break;
        case ithMysteryTrader:
            ibmp = 6;
            break;
        default:
            ibmp = 5;
        }
        SelectPalette(hdc, vhpal, FALSE);
        RealizePalette(hdc);
        if (lpth->ith != ithWormhole && lpth->ith != ithMysteryTrader) {
            PatBlt(hdc, xLeft + 16, yTop + 68, 2, 38, PATCOPY);
            SelectObject(hdc, hbrButtonHilite);
            PatBlt(hdc, xLeft + 2, yTop + 68, 15, 1, PATCOPY);
            PatBlt(hdc, xLeft + 1, yTop + 69, 15, 1, PATCOPY);
            PatBlt(hdc, xLeft + 52, yTop + 68, 18, 2, PATCOPY);
            PatBlt(hdc, xLeft + 68, yTop + 2, 2, 66, PATCOPY);
            PatBlt(hdc, xLeft + 69, yTop + 1, 1, 1, PATCOPY);
            PatBlt(hdc, xLeft + 17, yTop + 104, 37, 2, PATCOPY);
            PatBlt(hdc, xLeft + 16, yTop + 105, 1, 1, PATCOPY);
            PatBlt(hdc, xLeft + 52, yTop + 70, 2, 34, PATCOPY);
            PatBlt(hdc, xLeft + 2, yTop + 2, 66, 66, BLACKNESS);
            PatBlt(hdc, xLeft + 18, yTop + 68, 34, 36, BLACKNESS);
            DibBlt(hdc, xLeft + 19, yTop + 71, 32, 32, hdibRaces, (iplrbmp & 7) * 0x20, (3 - (iplrbmp >> 3)) * 0x20, 32, 32, 13369376);
        } else {
            SelectObject(hdc, hbrButtonHilite);
            PatBlt(hdc, xLeft + 2, yTop + 68, 68, 1, PATCOPY);
            PatBlt(hdc, xLeft + 1, yTop + 69, 69, 1, PATCOPY);
            PatBlt(hdc, xLeft + 68, yTop + 2, 2, 66, PATCOPY);
            PatBlt(hdc, xLeft + 69, yTop + 1, 1, 1, PATCOPY);
            PatBlt(hdc, xLeft + 2, yTop + 2, 66, 66, BLACKNESS);
        }
        SelectObject(hdc, hbrSav);
        DibBlt(hdc, xLeft + 2, yTop + 2, 64, 64, hdibThings, ibmp * 64, 0, 64, 64, 13369376);
        switch (lpth->ith) {
        case ithMineralPacket:
            xLeft += 80;
            SetTextColor(hdc, crButtonText);
            SetBkColor(hdc, crButtonFace);
            SelectObject(hdc, rghfontArial8[1]);
            if (lpth->thp.iWarp != 0) {
                CchGetString(idsTravelingWarpD, szT);
                c = _wsprintf(szWork, szT, lpth->thp.iWarp + 4);
                TextOut(hdc, xLeft, yTop, szWork, c);
                yTop += dyArial8 + 2;
                CchGetString(idsDestination, szT);
                psz = PszGetPlanetName(lpth->thp.idPlanet);
                strcat(szT, psz);
                TextOut(hdc, xLeft, yTop, szT, strlen(szT));
            }
            yTop += (int16_t)(3 * dyArial8) / 2;
            xLeft += LOWORD(GetTextExtent(hdc, rgszMinerals[2], strlen(rgszMinerals[2])));
            for (i = 0; i < 3; i++) {
                c = _wsprintf(szWork, PszGetCompressedString(idsS2), rgszMinerals[i]);
                RightTextOut(hdc, xLeft, yTop, szWork, c, 0);
                c = _wsprintf(szWork, PCTDKT, lpth->thp.rgwtMin[i]);
                TextOut(hdc, xLeft, yTop, szWork, c);
                yTop += dyArial8 + 2;
            }
            break;
        case ithWormhole:
            xLeft += 94;
            SetTextColor(hdc, crButtonText);
            SetBkColor(hdc, crButtonFace);
            SelectObject(hdc, rghfontArial8[1]);
            cch = CchGetString(idsLocation, szT);
            xLeft += LOWORD(GetTextExtent(hdc, szT, cch)) + 20;
            RightTextOut(hdc, xLeft - 4, yTop, szT, cch, 0);
            cch = CchGetString(idsDD5, szT);
            c = _wsprintf(szWork, szT, lpth->pt.x, lpth->pt.y);
            TextOut(hdc, xLeft, yTop, szWork, c);
            yTop += (int16_t)(3 * dyArial8) / 2;
            c = CchGetString(idsDestination2, szWork);
            RightTextOut(hdc, xLeft - 4, yTop, szWork, c, 0);
            if ((1 << idPlayer & lpth->thw.grbitPlrTrav) != 0) {
                lpthDest = LpthFromId(lpth->thw.idPartner);
                if (lpthDest != 0) {
                    c = _wsprintf(szWork, szT, lpthDest->pt.x, lpthDest->pt.y);
                    goto L_1a0b;
                }
            }
            c = CchGetString(idsUnknown2, szWork);
        L_1a0b:
            TextOut(hdc, xLeft, yTop, szWork, c);
            yTop += (int16_t)(3 * dyArial8) / 2;
            c = CchGetString(idsStability, szWork);
            RightTextOut(hdc, xLeft - 4, yTop, szWork, c, 0);
            c = CchGetString(PctWormholeMoves(lpth) + 967, szWork);
            TextOut(hdc, xLeft, yTop, szWork, c);
            break;
        case ithMysteryTrader:
            xLeft += 80;
            SetTextColor(hdc, crButtonText);
            SetBkColor(hdc, crButtonFace);
            SelectObject(hdc, rghfontArial8[1]);
            SetRect(&rc, xLeft, yTop, prc->right - 8, prc->bottom - 8);
            if ((1 << idPlayer & lpth->tht.grbitPlr) == 0) {
                psz = PszGetCompressedString(idsTraderRequestsInterestedPartiesSendFleetLeast);
                yTop += DrawText(hdc, psz, strlen(psz), &rc, DT_WORDBREAK | DT_NOPREFIX) + 8;
            }
            cch = _wsprintf(szWork, PszGetCompressedString(idsTraderTravelingWarpD), lpth->tht.iWarp);
            TextOut(hdc, xLeft, yTop, szWork, cch);
            break;
        case ithMinefield:
            xLeft += 80;
            SetTextColor(hdc, crButtonText);
            SetBkColor(hdc, crButtonFace);
            SelectObject(hdc, rghfontArial8[1]);
            CchGetString(idsLocationDD, szT);
            c = _wsprintf(szWork, szT, lpth->pt.x, lpth->pt.y);
            TextOut(hdc, xLeft, yTop, szWork, c);
            yTop += dyArial8 + 2;
            CchGetString(idsFieldTypeS, szT);
            c = _wsprintf(szWork, szT, rgszMineField[lpth->thm.iType]);
            TextOut(hdc, xLeft, yTop, szWork, c);
            yTop += dyArial8 + 2;
            CchGetString(idsFieldRadiusDLYLdMines, szT);
            c = _wsprintf(szWork, szT, LOWORD((int32_t)sqrt((double)lpth->thm.cMines)), lpth->thm.cMines);
            TextOut(hdc, xLeft, yTop, szWork, c);
            yTop += dyArial8 + 2;
            t_merge_1d8c_0001 = GetRaceStat(&rgplr[lpth->iplr], rsMajorAdv) != raMines;
            pctDecay = (int16_t)((t_merge_1d8c_0001 * 3 + 1) * CPlanetsInCircle(lpth->pt, lpth->thm.cMines) + 2);
            if (pctDecay > 50) {
                pctDecay = 50;
            }
            if (lpth->thm.fDetonate != 0) {
                pctDecay += 25;
            }
            lDecay = (int32_t)(lpth->thm.cMines * pctDecay) / 100;
            if (lDecay < pctDecay) {
                lDecay = pctDecay;
            }
            if (lpth->thm.iType != mineSpeedBump) {
                lDecay = 10 <= lDecay ? lDecay : 10;
            }
            CchGetString(idsDecayRateLdYear, szT);
            c = _wsprintf(szWork, szT, lDecay);
            TextOut(hdc, xLeft, yTop, szWork, c);
            yTop += dyArial8 + 2;
            if (lpth->iplr == idPlayer) {
                GetMineFieldCounts(lpth->idFull, &i, &c2);
                CchGetString(idsFieldDD, szT);
                c = _wsprintf(szWork, szT, i, c2);
                TextOut(hdc, xLeft, yTop, szWork, c);
                yTop += dyArial8 + 2;
            }
        }
        break;
    default:
        if (sel.scan.idpl != -1 && FLookupPlanet(sel.scan.idpl, &pl) != 0) {
            fShortLabels = FALSE;
            plrSav = rgplr[idPlayer];
            rc = *prc;
            if (GetRaceStat(&rgplr[idPlayer], rsMajorAdv) == raTerra && pl.iPlayer != -1 &&
                (idPlayer == pl.iPlayer || rgplr[idPlayer].rgmdRelation[pl.iPlayer] == 1)) {
                for (c = 0; c < 3; c++) {
                    rgplr[idPlayer].rgEnvVar[c] = rgplr[pl.iPlayer].rgEnvVar[c];
                    rgplr[idPlayer].rgEnvVarMin[c] = rgplr[pl.iPlayer].rgEnvVarMin[c];
                    rgplr[idPlayer].rgEnvVarMax[c] = rgplr[pl.iPlayer].rgEnvVarMax[c];
                }
            }
            SelectObject(hdc, rghfontArial8[0]);
            dxRLabels = LOWORD(GetTextExtent(hdc, PszGetCompressedString(idsN999mr), 5)) + 6;
            SelectObject(hdc, rghfontArial8[1]);
            dxLabels = LOWORD(GetTextExtent(hdc, rgszPlanetAttr[1], strlen(rgszPlanetAttr[1]))) + 6;
            if (dxLabels * 4 > rc.right) {
                fShortLabels = TRUE;
                dxLabels = LOWORD(GetTextExtent(hdc, rgszPlanetAttr[1], 4)) + 6;
            }
            xL = rc.left + dxLabels;
            xR = rc.right - dxRLabels;
            dyRow = (int16_t)(rc.bottom - rc.top - dyArial8 * 4 - 2) / 6;
            dyRow = dyRow + 1 & 0xfffe;
            yCur = rc.top + 2;
            if (pl.fStarbase != 0) {
                hdcMem_2201 = CreateCompatibleDC(hdc);
                hbmpSav = SelectObject(hdcMem_2201, hbmpMono);
                crTextSav = SetTextColor(hdc, 0);
                crBkSav = SetBkColor(hdc, 0xffffff);
                BitBlt(hdc, rc.right - 22, yCur + 2, 13, 16, hdcMem_2201, 0, 12, SRCAND);
                SetTextColor(hdc, 0xffff);
                SetBkColor(hdc, 0);
                BitBlt(hdc, rc.right - 22, yCur + 2, 13, 16, hdcMem_2201, 0, 12, SRCPAINT);
                SetTextColor(hdc, crTextSav);
                SetBkColor(hdc, crBkSav);
                SelectObject(hdcMem_2201, hbmpSav);
                DeleteDC(hdcMem_2201);
            }
            if (pl.det >= detSome) {
                c = CchGetString((fShortLabels == 0) + 548, szWork);
                dx = LOWORD(GetTextExtent(hdc, szWork, c));
                SetTextColor(hdc, crButtonText);
                TextOut(hdc, xL, yCur, szWork, c);
                dNum = PctPlanetDesirability(&pl, idPlayer);
                c = _wsprintf(szWork, PCTDPCTPCT, dNum);
                SetTextColor(hdc, dNum >= 0 ? 32512 : 0xff);
                TextOut(hdc, xL + dx, yCur, szWork, c);
                if (fShortLabels == 0) {
                    dx += LOWORD(GetTextExtent(hdc, szWork, c));
                    dBest = PctPlanetOptValue(&pl, idPlayer);
                    if (dBest > dNum) {
                        if (dBest > 0) {
                            SetTextColor(hdc, dBest > 10 ? 32512 : 32639);
                        }
                        c = _wsprintf(szWork, " (%d%%)", dBest);
                        TextOut(hdc, xL + dx, yCur, szWork, c);
                    }
                }
            }
            SetTextColor(hdc, crButtonText);
            if (pl.iPlayer != -1) {
                strcpy(szT, PszGetCompressedString((fShortLabels == 0) + 546));
            }
            if (pl.det == detAll) {
                c = strlen(szT);
                c += CommaFormatLong(&szT[c], (uint32_t)(pl.rgwtMin[3] * 100));
                RightTextOut(hdc, xR, yCur, szT, c, 0);
            } else if (pl.iPlayer == -1) {
                c = CchGetString(idsUninhabited, szT);
                RightTextOut(hdc, xR, yCur, szT, c, 0);
            } else {
                if (pl.det >= detSome) {
                    l = (int32_t)(pl.uPopGuess * 4);
                    strcpy(szWork, szT);
                    c = strlen(szT);
                    if (l > 0) {
                        c += _wsprintf(&szWork[c], PszGetCompressedString(idsCLd00), 177, l);
                    } else {
                        c += CchGetString(idsMsg1264, &szWork[c]);
                    }
                    RightTextOut(hdc, xR, yCur, szWork, c, 0);
                }
                SetTextColor(hdc, 0xff);
                RightTextOut(hdc, xR, yCur + dyArial8 - 2, PszPlayerName(pl.iPlayer, FALSE, TRUE, FALSE, 0, NULL), 0, 0);
            }
            yCur += dyArial8 - 2;
            dNum = game.turn - pl.turn;
            if (dNum == 0) {
                c = _wsprintf(szWork, PszGetCompressedString(fShortLabels == 0 ? idsReportCurrent : idsCurrent));
            } else if (fShortLabels != 0) {
                c = _wsprintf(szWork, PszGetCompressedString(idsOld2), dNum);
            } else {
                c = _wsprintf(szWork, PszGetCompressedString(idsReportDYear), dNum);
                if (dNum > 1) {
                    strcat(szWork, "s");
                    c++;
                }
                c += CchGetString(idsOld, &szWork[c]);
            }
            SetTextColor(hdc, dNum > 5 ? 0xff : 0);
            TextOut(hdc, xL, yCur, szWork, c);
            yCur += dyArial8;
            hbrSav = SelectObject(hdc, hbrButtonShadow);
            PatBlt(hdc, xL, yCur, xR - xL, 1, PATCOPY);
            PatBlt(hdc, xL + 1, yCur + 1, xR - xL - 2, 3 * dyRow - 1, BLACKNESS);
            PatBlt(hdc, xL, yCur, 1, 3 * dyRow, PATCOPY);
            PatBlt(hdc, xL + 2, yCur + dyRow, xR - xL - 4, 1, PATCOPY);
            PatBlt(hdc, xL + 2, dyRow * 2 + yCur, xR - xL - 4, 1, PATCOPY);
            SelectObject(hdc, hbrButtonHilite);
            PatBlt(hdc, xR - 1, yCur + 1, 1, 3 * dyRow, PATCOPY);
            PatBlt(hdc, xL, 3 * dyRow + yCur, xR - xL, 1, PATCOPY);
            SetTextColor(hdc, crButtonText);
            SetBkMode(hdc, TRANSPARENT);
            fCanTerraform = FCanTerraformLppl(&pl, rgMin, rgMax, rgCost, TRUE);
            dx = xR - xL - 4;
            dy = (dyRow - dyArial8) >> 1;
            i = 0;
            while (i < 3) {
                iMin = rgplr[idPlayer].rgEnvVarMin[i];
                iMax = rgplr[idPlayer].rgEnvVarMax[i];
                iCur = pl.rgEnvVar[i];
                RightTextOut(hdc, xL - 2, yCur + dy, fShortLabels == 0 ? rgszPlanetAttr[i] : rgszPlanetAttrAbbr[i], 0, 0);
                if (pl.det >= detSome) {
                    psz = PszCalcEnvVar(i, iCur);
                    c = strlen(psz);
                    SelectObject(hdc, rghfontArial8[0]);
                    TextOut(hdc, xR + 2, yCur + dy, psz, c);
                }
                SelectObject(hdc, rghfontArial8[1]);
                SelectObject(hdc, rghbrPlanetAttr[i][0]);
                PatBlt(hdc, xL + 2 + MulDiv(iMin, dx, 100), yCur + 2, MulDiv(iMax - iMin, dx, 100), dyRow - 3, PATCOPY);
                if (pl.det >= detSome) {
                    SelectObject(hdc, rghbrPlanetAttr[i][1]);
                    pt.x = xL + 2 + MulDiv(pl.rgEnvVarOrig[i], dx, 100);
                    pt.y = dyRow / 2 + yCur;
                    c = dyRow / 4 - 1;
                    if (c < 2) {
                        c = 2;
                    }
                    PatBlt(hdc, pt.x - c, pt.y, c * 2 + 1, 1, PATCOPY);
                    PatBlt(hdc, pt.x, pt.y - c, 1, c * 2 + 1, PATCOPY);
                    yTop = yCur + 3;
                    yBot = yCur + dyRow - 3;
                    c = 1;
                    xBeg = xL + 2 + MulDiv(iCur, dx, 100);
                    while (1) {
                        PatBlt(hdc, xBeg, yTop, 1, 1, PATCOPY);
                        PatBlt(hdc, xBeg + c - 1, yTop++, 1, 1, PATCOPY);
                        if (yTop > yBot)
                            break;
                        PatBlt(hdc, xBeg, yBot, 1, 1, PATCOPY);
                        PatBlt(hdc, xBeg + c - 1, yBot--, 1, 1, PATCOPY);
                        xBeg--;
                        c += 2;
                    }
                    if (fCanTerraform != 0) {
                        yTop--;
                        if (rgMin[i] != -1) {
                            dxBar = 0 <= iCur - rgMin[i] ? iCur - rgMin[i] : 0;
                        } else {
                            dxBar = 0;
                        }
                        xBeg = xL + 2 + MulDiv(iCur - dxBar, dx, 100);
                        if (rgMax[i] != -1) {
                            dxBar = 0 <= rgMax[i] - iCur ? rgMax[i] - iCur : 0;
                        } else {
                            dxBar = 0;
                        }
                        xEnd = xL + 2 + MulDiv(iCur + dxBar, dx, 100);
                        PatBlt(hdc, xBeg, yTop, xEnd - xBeg + 1, 1, PATCOPY);
                    }
                }
                i++;
                yCur += dyRow;
            }
            yCur += dyArial8 >> 1;
            SelectObject(hdc, hbrButtonShadow);
            PatBlt(hdc, xL, yCur, xR - xL, 1, PATCOPY);
            PatBlt(hdc, xL + 1, yCur + 1, xR - xL - 2, 3 * dyRow + 1, BLACKNESS);
            PatBlt(hdc, xL, yCur, 1, 3 * dyRow + 2, PATCOPY);
            SelectObject(hdc, hbrButtonHilite);
            PatBlt(hdc, xR - 1, yCur + 1, 1, 3 * dyRow + 2, PATCOPY);
            PatBlt(hdc, xL, 3 * dyRow + yCur + 2, xR - xL, 1, PATCOPY);
            SelectObject(hdc, rghfontArial7[0]);
            c = _wsprintf(szWork, PCTD, cMinGrafMax);
            dxNum = LOWORD(GetTextExtent(hdc, szWork, c));
            dxBar = xR - xL - 3;
            cNum = dxBar / ((dxNum >> 1) + dxNum);
            dNum = cMinGrafMax / cNum;
            if (cMinGrafMax < 500) {
                dNum = (int16_t)(dNum + 49) / 50 * 10;
            } else if (cMinGrafMax < 1000) {
                dNum = (int16_t)(dNum + 49) / 50 * 50;
            } else if (cMinGrafMax < 2500) {
                dNum = (int16_t)(dNum + 99) / 100 * 100;
            } else if (cMinGrafMax < 7500) {
                dNum = (int16_t)(dNum + 249) / 250 * 250;
            } else if (cMinGrafMax < 15000) {
                dNum = (int16_t)(dNum + 499) / 500 * 500;
            } else {
                dNum = (int16_t)(dNum + 999) / 1000 * 1000;
            }
            cNum = cMinGrafMax / dNum;
            SetTextColor(hdc, crButtonText);
            dy = 3 * dyRow + yCur + 4;
            for (i = 0; i <= cNum; i++) {
                xBeg = LOWORD((int32_t)((int32_t)((uint32_t)(i * dNum) * dxBar) / cMinGrafMax)) + xL;
                PatBlt(hdc, xBeg, yCur + 2, 1, 3 * dyRow - 1, PATCOPY);
                c = _wsprintf(szWork, PCTD, i * dNum);
                CtrTextOut(hdc, xBeg, dy, szWork, c);
            }
            RightTextOut(hdc, xL - 4, dy, "kT", 2, 0);
            if (pl.iPlayer == idPlayer) {
                EstMineralsMined(&pl, rgl, -1, FALSE);
            } else {
                rgl[2] = 0;
                rgl[1] = 0;
                rgl[0] = 0;
                if (pl.iPlayer == -1) {
                    for (ifl = 0; ifl < cFleet; ifl++) {
                        lpfl = rglpfl[ifl];
                        if (rglpfl[ifl] == 0)
                            break;
                        if (lpfl->idPlanet == pl.id && lpfl->iPlayer == idPlayer && lpfl->fDead == 0 && lpfl->lpplord->rgord[0].grTask == grTaskMine) {
                            cMines = CMineFromLpfl(lpfl);
                            if (cMines > 0) {
                                EstMineralsMined(&pl, rglT, cMines, FALSE);
                                for (iT = 0; iT < 3; iT++) {
                                    rgl[iT] += rglT[iT];
                                }
                            }
                        }
                    }
                }
            }
            SelectObject(hdc, rghfontArial8[1]);
            dy = ((dyRow - dyArial8) >> 1) + 2;
            i = 0;
            while (i <= 2) {
                SetTextColor(hdc, rgcrMinerals[i]);
                t_merge_3357_0001 = fShortLabels != 0 ? 4 : strlen(rgszMinerals[i]);
                RightTextOut(hdc, xL - 2, yCur + dy, rgszMinerals[i], t_merge_3357_0001, 0);
                dx = LOWORD((int32_t)((int32_t)(dxBar * (cMinGrafMax < rgl[i] + pl.rgwtMin[i] ? cMinGrafMax : rgl[i] + pl.rgwtMin[i])) / cMinGrafMax));
                SetRect(&rcGauge, xL + 1, yCur + 4, xL + dx + 1, yCur + dyRow - 1);
                if (dx != 0) {
                    FillRect(hdc, &rcGauge, rghbrMinSum[i][1]);
                }
                if ((int32_t)(rgl[i] + pl.rgwtMin[i]) > cMinGrafMax) {
                    SetTextColor(hdc, crButtonText);
                    TextOut(hdc, xR, yCur + dy, "+", 1);
                }
                dx = LOWORD((int32_t)((int32_t)(dxBar * (cMinGrafMax < pl.rgwtMin[i] ? cMinGrafMax : pl.rgwtMin[i])) / cMinGrafMax));
                SetRect(&rcGauge, xL + 1, yCur + 4, xL + dx + 1, yCur + dyRow - 1);
                if (dx != 0) {
                    FillRect(hdc, &rcGauge, rghbrMinSum[i][0]);
                }
                if (pl.det >= detSome) {
                    for (iPass = 0; iPass < 2; iPass++) {
                        SelectObject(hdc, rghbrMinSum[i][iPass]);
                        yTop = yCur + 4;
                        yBot = yCur + dyRow - 2;
                        c = 1;
                        xBeg = xL + 1 + iPass + MulDiv(100 >= pl.rgMinConc[i] ? pl.rgMinConc[i] : 100, dxBar - 8, 100);
                        while (1) {
                            PatBlt(hdc, xBeg, yTop++, c, 1, PATCOPY);
                            if (yTop > yBot)
                                break;
                            PatBlt(hdc, xBeg--, yBot--, c, 1, PATCOPY);
                            c += 2;
                        }
                    }
                }
                i++;
                yCur += dyRow;
            }
            SetBkMode(hdc, OPAQUE);
            SelectObject(hdc, hbrSav);
            rgplr[idPlayer] = plrSav;
        } else if (sel.scan.idpl != -1) {
            hbmpSav = SelectObject(hdcMem, hbmpUnknownPlanet);
            SetTextColor(hdc, 0);
            BitBlt(hdc, ((prc->right - prc->left - 0x40) >> 1) + prc->left, ((prc->bottom - prc->top - 0x40) >> 1) + prc->top, 64, 64, hdcMem, 0, 0, SRCCOPY);
            SelectObject(hdcMem, hbmpSav);
        }
    case grobjNone:
        break;
    }
    SetBkMode(hdc, bkMode);
    SetTextColor(hdc, crFore);
    SetBkColor(hdc, crBack);
    DeleteDC(hdcMem);
    return;
}
