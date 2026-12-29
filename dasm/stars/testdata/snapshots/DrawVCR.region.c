void DrawVCR(HDC hdc, int16_t iStart, int16_t iEnd) {
    int16_t ctok;
    int16_t ibmpRace;
    int16_t bkMode;
    HBRUSH  hbrSav;
    int32_t dpShields;
    int16_t itokT;
    int32_t dpT;
    int16_t fCreatedDC;
    int32_t dpArmor;
    int16_t y;
    uint8_t rgfSeen[256];
    int16_t c;
    int16_t i;
    uint8_t brcT;
    SHDEF  *lpshdef;
    int16_t ibmp;
    int16_t csh;
    char   *psz;
    int16_t dx;
    int16_t j;
    char    szT[96];
    int16_t fJam;
    RECT    rc;
    int16_t x;
    int16_t cshT;
    int32_t dpShT;
    DV      dv;
    int16_t xT;
    int16_t cshNew;
    HBRUSH  hbrSav_38e7;
    char   *t_merge_2766_0001;
    uint8_t t_merge_2d54_0001;

    fCreatedDC = hdc == 0;
    if (fCreatedDC != 0) {
        hdc = GetDC(hwndVCRDlg);
    }
    hbrSav = SelectObject(hdc, hbrButtonFace);
    bkMode = SetBkMode(hdc, TRANSPARENT);
    memset(rgfSeen, 0, 0x100);
    GetClientRect(hwndVCRDlg, &rc);
    if (iStart == -2) {
        PatBlt(hdc, dxyVCRBoard + 10, 0, rc.right - dxyVCRBoard - 10, dxyVCRBoard + 8, PATCOPY);
        iStart = -1;
    }
    SelectObject(hdc, hbrButtonShadow);
    if (iStart == -1) {
        PatBlt(hdc, 8, 8, dxyVCRBoard, 2, PATCOPY);
        PatBlt(hdc, 8, 8, 2, dxyVCRBoard, PATCOPY);
        SelectObject(hdc, hbrButtonHilite);
        PatBlt(hdc, 9, dxyVCRBoard + 6, dxyVCRBoard - 1, 1, PATCOPY);
        PatBlt(hdc, 8, dxyVCRBoard + 7, dxyVCRBoard, 1, PATCOPY);
        PatBlt(hdc, dxyVCRBoard + 6, 9, 1, dxyVCRBoard - 3, PATCOPY);
        PatBlt(hdc, dxyVCRBoard + 7, 8, 1, dxyVCRBoard - 2, PATCOPY);
        SelectObject(hdc, hbrButtonShadow);
        for (i = 1; i < 10; i++) {
            PatBlt(hdc, (dxyVCRSquare + 3) * i + 9, 10, 1, dxyVCRBoard - 4, PATCOPY);
            PatBlt(hdc, 10, (dxyVCRSquare + 3) * i + 9, dxyVCRBoard - 4, 1, PATCOPY);
        }
        x = dxyVCRBoard + 14;
        y = 8;
        SelectObject(hdc, rghfontArial8[1]);
        c = _wsprintf(szWork, PszGetCompressedString(idsPhaseDDRoundDD), viStepVCRCur + 2, vcStepVCR + 2, viRound + 1, vcRound + 1);
        TextOut(hdc, x, y, szWork, c);
        y += dyArial8 + 4;
        c = _wsprintf(szWork, PszGetCompressedString(idsPlaybackSpeedD), viSpeedVCR + 1);
        dx = LOWORD(GetTextExtent(hdc, szWork, c));
        TextOut(hdc, x, y, szWork, c);
        ptSpeedVCR.x = x;
        ptSpeedVCR.y = y;
        SetRect(rgrcBuildSpin, x + dx, y, x + dx + 14, y + 14);
        rgrcBuildSpin[1] = rgrcBuildSpin[0];
        OffsetRect(&rgrcBuildSpin[1], 14, 0);
        for (i = 0; i < 2; i++) {
            DrawBtn(hdc, &rgrcBuildSpin[i], (i == 0 ? 2 : 3) | 0x20, FALSE, NULL);
        }
        if (viStepVCRCur >= 0) {
            y += dyArial8 + 4;
            psz = PszPlayerName(vrgtok[vlpbrVCR->itok].iplr, TRUE, TRUE, TRUE, 0, NULL);
            TextOut(hdc, x, y, szWork, strlen(psz));
            y += dyArial8;
            if (vlpbrVCR->itok == viVCRFocus) {
                SetTextColor(hdc, 8323072);
            }
            if (vrgtok[vlpbrVCR->itok].grobj == grobjPlanet) {
                lpshdef = rglpshdefSB[vrgtok[vlpbrVCR->itok].iplr] + (vrgtok[vlpbrVCR->itok].ishdef - 16);
            } else {
                lpshdef = rglpshdef[vrgtok[vlpbrVCR->itok].iplr] + vrgtok[vlpbrVCR->itok].ishdef;
            }
            csh = vrgtok[vlpbrVCR->itok].csh;
            if (csh > 1) {
                c = _wsprintf(szWork, PszGetCompressedString(idsSD), lpshdef->hul.szClass, csh);
            } else {
                fstrcpy(szWork, lpshdef->hul.szClass);
                c = strlen(szWork);
            }
            TextOut(hdc, x, y, szWork, c);
            y += dyArial8;
            SetTextColor(hdc, crButtonText);
            fJam = 0;
            if (vlpbrVCR->ctok > 0) {
                psz = PszPlayerName(vrgtok[vlpbrVCR->itokAttack].iplr, FALSE, TRUE, TRUE, 0, NULL);
                c = _wsprintf(szT, PszGetCompressedString(idsAttacksS), psz);
                TextOut(hdc, x, y, szT, c);
                y += dyArial8;
                if (vlpbrVCR->rgkill[0].dv.dp != 0) {
                    SetTextColor(hdc, 127);
                }
                if (vrgtok[vlpbrVCR->itokAttack].grobj == grobjPlanet) {
                    lpshdef = rglpshdefSB[vrgtok[vlpbrVCR->itokAttack].iplr] + (vrgtok[vlpbrVCR->itokAttack].ishdef - 16);
                } else {
                    lpshdef = rglpshdef[vrgtok[vlpbrVCR->itokAttack].iplr] + vrgtok[vlpbrVCR->itokAttack].ishdef;
                }
                csh = vrgtok[vlpbrVCR->itokAttack].csh;
                if (csh > 1) {
                    c = _wsprintf(szWork, PszGetCompressedString(idsSD), lpshdef->hul.szClass, csh);
                } else {
                    fstrcpy(szWork, lpshdef->hul.szClass);
                    c = strlen(szWork);
                }
                TextOut(hdc, x, y, szWork, c);
                y += dyArial8;
                SetTextColor(hdc, crButtonText);
                brcT = vrgtok[vlpbrVCR->itokAttack].brc;
                dpArmor = 0;
                dpShields = 0;
                j = 0;
                for (i = vlpbrVCR->ctok; i > 0; i--) {
                    itokT = vlpbrVCR->rgkill[i - 1].itok;
                    if (itokT == vlpbrVCR->itokAttack && fJam == 0) {
                        fJam |= vlpbrVCR->rgkill[i - 1].grfWeapon & (bitFNoHit | bitFDeflected);
                    }
                    j += vlpbrVCR->rgkill[i - 1].cshKill;
                    if (rgfSeen[itokT] == 0) {
                        rgfSeen[itokT] = 1;
                        GetVCRStats(itokT, &dpT, NULL, &dpShT, &cshT);
                        dpArmor += vrgdpVCR[itokT] - dpT;
                        dpShields += dpShT;
                    }
                }
                c = _wsprintf(szWork, PszGetCompressedString(idsDDDoing), brcT & 0xf, brcT >> 4);
                TextOut(hdc, x, y, szWork, c);
                y += dyArial8;
                if (dpShields != 0) {
                    CchGetString(idsAnd, szT);
                    t_merge_2766_0001 = dpArmor > 0 ? szT : j > 0 ? "," : ".";
                    c = _wsprintf(szWork, PszGetCompressedString(idsLdDamageShieldsS), dpShields, t_merge_2766_0001);
                    TextOut(hdc, x, y, szWork, c);
                    y += dyArial8;
                }
                if (dpArmor != 0) {
                    c = _wsprintf(szWork, PszGetCompressedString(idsLdDamageArmorC), dpArmor, j <= 0 ? 46 : 44);
                    TextOut(hdc, x, y, szWork, c);
                    y += dyArial8;
                }
                if ((fJam & 0x40) != 0 && dpShields == 0 && dpArmor == 0) {
                    psz = PszGetCompressedString(idsDamage3);
                    TextOut(hdc, x, y, psz, strlen(psz));
                    y += dyArial8;
                }
                if (j > 0) {
                    c = _wsprintf(szWork, PszGetCompressedString(idsDestroyingDShip), j);
                    if (j == 1) {
                        strcpy(&szWork[c], ".");
                        c++;
                    } else {
                        strcpy(&szWork[c], "s.");
                        c += 2;
                    }
                    TextOut(hdc, x, y, szWork, c);
                    y += dyArial8;
                }
            }
            if (fJam != 0) {
                SetTextColor(hdc, 127);
                c = CchGetString((fJam & 0x40) != 0 && dpArmor == 0 ? idsTorpedoesDeflected2 : idsTorpedoesDeflected, szWork);
                TextOut(hdc, x, y, szWork, c);
                y += dyArial8;
                SetTextColor(hdc, crButtonText);
            }
        }
        if (vbrcVCRFocus != 0xff) {
            y = 200;
            c = _wsprintf(szWork, PszGetCompressedString(idsSelectionDD), vbrcVCRFocus & 0xf, vbrcVCRFocus >> 4);
            TextOut(hdc, x, y, szWork, c);
            y += dyArial8;
            if (viVCRFocus >= 0) {
                csh = 0;
                psz = PszPlayerName(vrgtok[viVCRFocus].iplr, TRUE, TRUE, TRUE, 0, NULL);
                c = strlen(psz);
                TextOut(hdc, x, y, szWork, c);
                y += dyArial8;
                if (vrgtok[viVCRFocus].grobj == grobjPlanet) {
                    lpshdef = rglpshdefSB[vrgtok[viVCRFocus].iplr] + (vrgtok[viVCRFocus].ishdef - 16);
                } else {
                    lpshdef = rglpshdef[vrgtok[viVCRFocus].iplr] + vrgtok[viVCRFocus].ishdef;
                }
                csh = vrgtok[viVCRFocus].csh;
                GetVCRStats(viVCRFocus, &dpT, &dv, &dpShields, &cshT);
                cshNew = cshT;
                cshT = csh - cshT;
                if (csh > 1 || cshT != 0) {
                    c = _wsprintf(szWork, PszGetCompressedString(idsSD), lpshdef->hul.szClass, csh);
                } else {
                    fstrcpy(szWork, lpshdef->hul.szClass);
                    c = strlen(szWork);
                }
                if (cshT != 0) {
                    c += _wsprintf(&szWork[c], " (-%d)", cshT);
                }
                SetTextColor(hdc, 8323072);
                TextOut(hdc, x, y, szWork, c);
                y += dyArial8;
                xT = (int16_t)(rc.right - (dxyVCRBoard + 14)) / 2 + x;
                SetTextColor(hdc, crButtonText);
                if (cshNew > 0) {
                    if (vrgtok[viVCRFocus].grobj == grobjPlanet) {
                        i = 0;
                    } else {
                        i = vrgtok[viVCRFocus].spd + 1;
                    }
                    t_merge_2d54_0001 = vrgtok[viVCRFocus].initMin >= 0xff ? 0 : vrgtok[viVCRFocus].initMin;
                    c = _wsprintf(szWork, PszGetCompressedString(idsInitiativeD), t_merge_2d54_0001);
                    TextOut(hdc, x, y, szWork, c);
                    c = _wsprintf(szWork, PszGetCompressedString(idsMovementS), &rgszSpeed[i * 3]);
                    TextOut(hdc, xT, y, szWork, c);
                    y += dyArial8;
                    c = _wsprintf(szWork, PszGetCompressedString(idsArmorLd), dpT);
                    TextOut(hdc, x, y, szWork, c);
                    if (dv.dp == 0) {
                        c = CchGetString(idsDamageNone, szWork);
                    } else {
                        csh -= cshT;
                        csh = LOWORD((int32_t)(dv.pctSh * csh) / 100);
                        if (csh <= 0) {
                            csh = 1;
                        }
                        dpT = (uint32_t)(dv.pctDp / 5);
                        if (dpT == 0) {
                            dpT = 1;
                        }
                        SetTextColor(hdc, 127);
                        if (vrgtok[viVCRFocus].grobj == grobjPlanet) {
                            c = _wsprintf(szWork, PszGetCompressedString(idsDamageD), LOWORD(dpT));
                        } else {
                            c = _wsprintf(szWork, PszGetCompressedString(idsDamageLdD), csh, LOWORD(dpT));
                        }
                    }
                    TextOut(hdc, xT, y, szWork, c);
                    SetTextColor(hdc, crButtonText);
                    y += dyArial8;
                    if ((uint32_t)((uint32_t)vrgtok[viVCRFocus].dpShield * cshNew) - dpShields <= 0) {
                        c = CchGetString(idsShieldsNone, szWork);
                    } else {
                        c = _wsprintf(szWork, PszGetCompressedString(idsShieldsLd), (uint32_t)((uint32_t)vrgtok[viVCRFocus].dpShield * cshNew) - dpShields);
                    }
                    TextOut(hdc, x, y, szWork, c);
                    y += dyArial8;
                    if (vrgtok[viVCRFocus].pctJam != 0) {
                        c = _wsprintf(szWork, PszGetCompressedString(idsJammingD), vrgtok[viVCRFocus].pctJam);
                        TextOut(hdc, x, y, szWork, c);
                        y += dyArial8;
                    }
                    if (vrgtok[viVCRFocus].grobj != grobjPlanet) {
                        if (vbrcVCRFocus != 0xff) {
                            i = vrgtok[viVCRFocus].mdTactic + 408;
                        } else {
                            i = 414;
                        }
                        if (i == 408) {
                            CchGetString(idsTacticSDMoves, szT);
                            c = _wsprintf(szWork, szT, PszGetCompressedString(i), vrgtok[viVCRFocus].dzDis);
                        } else {
                            CchGetString(idsTacticS, szT);
                            c = _wsprintf(szWork, szT, PszGetCompressedString(i));
                        }
                        TextOut(hdc, x, y, szWork, c);
                        y += dyArial8;
                    }
                    if (i != 414) {
                        CchGetString(idsPrimayTargetS, szT);
                        i = vrgtok[viVCRFocus].mdTarget1 + 400;
                        c = _wsprintf(szWork, szT, PszGetCompressedString(i));
                        TextOut(hdc, x, y, szWork, c);
                        y += dyArial8;
                        CchGetString(idsSecondaryTargetS, szT);
                        i = vrgtok[viVCRFocus].mdTarget2 + 400;
                        c = _wsprintf(szWork, szT, PszGetCompressedString(i));
                        TextOut(hdc, x, y, szWork, c);
                        y += dyArial8;
                    }
                } else {
                    c = CchGetString(idsDead3, szWork);
                    TextOut(hdc, x, y, szWork, c);
                    y += 5 * dyArial8;
                }
                SetRect(&rc, x, y + 4, x + dyArial8 + 4, y + dyArial8 + 8);
                DrawBtn(hdc, &rc, 8, FALSE, "?");
            }
        }
        iStart = 0;
        iEnd = 99;
    }
    for (i = iStart; i <= iEnd; i++) {
        x = i % 10;
        y = i / 10;
        PatBlt(hdc, (dxyVCRSquare + 3) * x + 10, (dxyVCRSquare + 3) * y + 10, dxyVCRSquare + 2, 1, BLACKNESS);
        PatBlt(hdc, (dxyVCRSquare + 3) * x + 10, (dxyVCRSquare + 3) * y + 10, 1, dxyVCRSquare + 2, BLACKNESS);
        PatBlt(hdc, (dxyVCRSquare + 3) * x + 10 + dxyVCRSquare + 1, (dxyVCRSquare + 3) * y + 10, 1, dxyVCRSquare + 2, BLACKNESS);
        PatBlt(hdc, (dxyVCRSquare + 3) * x + 10, (dxyVCRSquare + 3) * y + 10 + dxyVCRSquare + 1, dxyVCRSquare + 2, 1, BLACKNESS);
        ctok = 0;
        ibmp = -1;
        dpT = 0;
        for (j = 0; j < vlpbdVCR->ctok; j++) {
            if (vrgtok[j].brc == (((y & 0xf) << 4 | (x & 0xf)) & 0xff) && vrgtok[j].csh > 0) {
                ctok++;
                dpT += (uint32_t)vrgtok[j].csh;
                if (ibmp == -1 || j == viVCRFocus) {
                    if (vrgtok[j].grobj == grobjPlanet) {
                        ibmp = rglpshdefSB[vrgtok[j].iplr][vrgtok[j].ishdef - 16].hul.ibmp;
                    } else {
                        ibmp = rglpshdef[vrgtok[j].iplr][vrgtok[j].ishdef].hul.ibmp;
                    }
                    ibmpRace = rgplr[vrgtok[j].iplr].iPlrBmp;
                }
            }
        }
        if (dpT < 32767) {
            csh = LOWORD(dpT);
        } else {
            csh = 32767;
        }
        if (ctok > 0) {
            PatBlt(hdc, (dxyVCRSquare + 3) * x + 10, (dxyVCRSquare + 3) * y + 10, dxyVCRSquare + 2, 1, BLACKNESS);
            PatBlt(hdc, (dxyVCRSquare + 3) * x + 10, (dxyVCRSquare + 3) * y + 10, 1, dxyVCRSquare + 2, BLACKNESS);
            PatBlt(hdc, (dxyVCRSquare + 3) * x + 10 + dxyVCRSquare + 1, (dxyVCRSquare + 3) * y + 10, 1, dxyVCRSquare + 2, BLACKNESS);
            PatBlt(hdc, (dxyVCRSquare + 3) * x + 10, (dxyVCRSquare + 3) * y + 10 + dxyVCRSquare + 1, dxyVCRSquare + 2, 1, BLACKNESS);
            DrawFleetBitmap(NULL, hdc, (dxyVCRSquare + 3) * x + 11, (dxyVCRSquare + 3) * y + 11, FALSE, ibmp, ctok, dxyVCRSquare < 64, ibmpRace, csh);
        } else {
            PatBlt(hdc, (dxyVCRSquare + 3) * x + 10, (dxyVCRSquare + 3) * y + 10, dxyVCRSquare + 2, dxyVCRSquare + 2, BLACKNESS);
        }
        if ((vbrcVCRFocus == (((y & 0xf) << 4 | (x & 0xf)) & 0xff) && viVCRFocus == -1) ||
            (viVCRFocus >= 0 && vrgtok[viVCRFocus].brc == (((y & 0xf) << 4 | (x & 0xf)) & 0xff) && vrgtok[viVCRFocus].csh > 0)) {
            hbrSav_38e7 = SelectObject(hdc, hbrBlue);
            PatBlt(hdc, (dxyVCRSquare + 3) * x + 10, (dxyVCRSquare + 3) * y + 10, dxyVCRSquare + 1, 2, PATCOPY);
            PatBlt(hdc, (dxyVCRSquare + 3) * x + 10, (dxyVCRSquare + 3) * y + 10, 2, dxyVCRSquare + 1, PATCOPY);
            PatBlt(hdc, (dxyVCRSquare + 3) * x + 10, (dxyVCRSquare + 3) * y + 10 + dxyVCRSquare, dxyVCRSquare + 1, 2, PATCOPY);
            PatBlt(hdc, (dxyVCRSquare + 3) * x + 10 + dxyVCRSquare, (dxyVCRSquare + 3) * y + 10, 2, dxyVCRSquare + 1, PATCOPY);
            SelectObject(hdc, hbrSav_38e7);
        }
    }
    if (vlpbrVCR->ctok > 0) {
        AnimateAttack(hdc);
    }
    SetBkMode(hdc, bkMode);
    SelectObject(hdc, hbrSav);
    if (fCreatedDC != 0) {
        ReleaseDC(hwndVCRDlg, hdc);
    }
    return;
}
