from __future__ import annotations

from dataclasses import dataclass, field, fields, is_dataclass
from types import UnionType
from typing import Any, List, TypeVar, Union, get_args, get_origin, get_type_hints


T = TypeVar("T")


def convert(value: Any, target: type[T] | Any) -> T:
    if value is None:
        return value
    origin = get_origin(target)
    args = get_args(target)
    if origin is list:
        return [convert(item, args[0]) for item in value]
    if origin is dict:
        return {convert(key, args[0]): convert(item, args[1]) for key, item in value.items()}
    if origin in (Union, UnionType):
        for candidate in args:
            if candidate is not type(None):
                return convert(value, candidate)
        return value
    if isinstance(target, type) and is_dataclass(target):
        hints = get_type_hints(target)
        unknown = set(value).difference(hints)
        if unknown:
            raise TypeError(f"unexpected fields for {target.__name__}: {sorted(unknown)}")
        values = {
            item.name: convert(value[item.name], hints[item.name])
            for item in fields(target)
            if item.name in value
        }
        return target(**values)
    return value


@dataclass(slots=True)
class Count:
    count: int = 0


@dataclass(slots=True)
class Code:
    name: str = ""
    code: str = ""
    multiple: int = 0
    decimal: int = 0
    last_price: float = 0.0


@dataclass(slots=True)
class CodePage:
    count: int = 0
    list: List[Code] = field(default_factory=list)


@dataclass(slots=True)
class CallAuction:
    time: str = ""
    price: int = 0
    match: int = 0
    unmatched: int = 0
    flag: int = 0


@dataclass(slots=True)
class CallAuctionPage:
    count: int = 0
    list: List[CallAuction] = field(default_factory=list)


@dataclass(slots=True)
class Gbbq:
    code: str = ""
    time: str = ""
    category: int = 0
    c1: float = 0.0
    c2: float = 0.0
    c3: float = 0.0
    c4: float = 0.0


@dataclass(slots=True)
class GbbqPage:
    count: int = 0
    list: List[Gbbq] = field(default_factory=list)


@dataclass(slots=True)
class GbbqCollection:
    by_code: dict[str, list[Gbbq]] = field(default_factory=dict)


@dataclass(slots=True)
class CompanyCategory:
    name: str = ""
    filename: str = ""
    start: int = 0
    length: int = 0


@dataclass(slots=True)
class FinanceInfo:
    market: int = 0
    code: str = ""
    liu_tong_gu_ben: float = 0.0
    province: int = 0
    industry: int = 0
    updated_date: int = 0
    ipo_date: int = 0
    zong_gu_ben: float = 0.0
    guo_jia_gu: float = 0.0
    fa_qi_ren_fa_ren_gu: float = 0.0
    fa_ren_gu: float = 0.0
    b_gu: float = 0.0
    h_gu: float = 0.0
    zhi_gong_gu: float = 0.0
    zong_zi_chan: float = 0.0
    liu_dong_zi_chan: float = 0.0
    gu_ding_zi_chan: float = 0.0
    wu_xing_zi_chan: float = 0.0
    gu_dong_ren_shu: float = 0.0
    liu_dong_fu_zhai: float = 0.0
    chang_qi_fu_zhai: float = 0.0
    zi_ben_gong_ji_jin: float = 0.0
    jing_zi_chan: float = 0.0
    zhu_ying_shou_ru: float = 0.0
    zhu_ying_li_run: float = 0.0
    ying_shou_zhang_kuan: float = 0.0
    ying_ye_li_run: float = 0.0
    tou_zi_shou_yi: float = 0.0
    jing_ying_xian_jin_liu: float = 0.0
    zong_xian_jin_liu: float = 0.0
    cun_huo: float = 0.0
    li_run_zong_he: float = 0.0
    shui_hou_li_run: float = 0.0
    jing_li_run: float = 0.0
    wei_fen_li_run: float = 0.0
    bao_liu1: float = 0.0
    bao_liu2: float = 0.0


@dataclass(slots=True)
class Block:
    name: str = ""
    index: str = ""
    type: int = 0
    codes: list[str] = field(default_factory=list)


@dataclass(slots=True)
class ZHBFiles:
    files: dict[str, bytes] = field(default_factory=dict)


@dataclass(slots=True)
class TdxZs:
    name: str = ""
    code: str = ""
    type: int = 0
    sub_type: int = 0
    ref: str = ""


@dataclass(slots=True)
class TdxBk:
    short: str = ""
    full: str = ""


@dataclass(slots=True)
class TdxStat:
    market: int = 0
    code: str = ""
    date: str = ""
    pettm: float = 0.0
    trend_days: int = 0
    change_pct: float = 0.0
    pe_static: float = 0.0
    div_yield: float = 0.0
    chg5: float = 0.0
    chg10: float = 0.0
    chg20: float = 0.0
    chg60: float = 0.0
    chg_ytd: float = 0.0
    fields: list[str] = field(default_factory=list)


@dataclass(slots=True)
class TdxStat2:
    market: int = 0
    code: str = ""
    date: str = ""
    block_index: str = ""
    amount: float = 0.0
    amount_prev: float = 0.0
    ipo_price: float = 0.0
    high52_w: float = 0.0
    low52_w: float = 0.0
    fields: list[str] = field(default_factory=list)


@dataclass(slots=True)
class TdxXgsg:
    market: int = 0
    code: str = ""
    date: str = ""
    issue_price: float = 0.0
    name: str = ""
    fields: list[str] = field(default_factory=list)


@dataclass(slots=True)
class SpBlock:
    name: str = ""
    codes: list[str] = field(default_factory=list)


@dataclass(slots=True)
class TdxHy:
    market: int = 0
    code: str = ""
    tdx_hy: str = ""
    sw_hy: str = ""


@dataclass(slots=True)
class MinutePoint:
    time: str = ""
    price: int = 0
    number: int = 0


@dataclass(slots=True)
class MinutePage:
    count: int = 0
    list: List[MinutePoint] = field(default_factory=list)


@dataclass(slots=True)
class Trade:
    time: str = ""
    price: int = 0
    volume: int = 0
    status: int = 0
    number: int = 0


@dataclass(slots=True)
class TradePage:
    count: int = 0
    list: List[Trade] = field(default_factory=list)


@dataclass(slots=True)
class ExMarket:
    market: int = 0
    category: int = 0
    name: str = ""
    short_name: str = ""


@dataclass(slots=True)
class ExInstrument:
    category: int = 0
    market: int = 0
    code: str = ""
    name: str = ""
    desc: str = ""


@dataclass(slots=True)
class ExQuote:
    market: int = 0
    code: str = ""
    pre_close: float = 0.0
    open: float = 0.0
    high: float = 0.0
    low: float = 0.0
    price: float = 0.0
    kai_cang: int = 0
    zong_liang: int = 0
    xian_liang: int = 0
    nei_pan: int = 0
    wai_pan: int = 0
    chi_cang: int = 0
    bid: list[float] = field(default_factory=list)
    bid_vol: list[int] = field(default_factory=list)
    ask: list[float] = field(default_factory=list)
    ask_vol: list[int] = field(default_factory=list)


@dataclass(slots=True)
class ExQuoteListItem:
    market: int = 0
    code: str = ""
    pre_close: float = 0.0
    open: float = 0.0
    high: float = 0.0
    low: float = 0.0
    price: float = 0.0
    zong_liang: int = 0
    amount: float = 0.0
    inner: int = 0
    outer: int = 0
    chi_cang: int = 0
    bid: list[float] = field(default_factory=list)
    bid_vol: list[int] = field(default_factory=list)
    ask: list[float] = field(default_factory=list)
    ask_vol: list[int] = field(default_factory=list)


@dataclass(slots=True)
class ExKline:
    datetime: str = ""
    open: float = 0.0
    high: float = 0.0
    low: float = 0.0
    close: float = 0.0
    position: int = 0
    trade: int = 0
    price: float = 0.0
    amount: float = 0.0


@dataclass(slots=True)
class ExMinuteTick:
    hour: int = 0
    minute: int = 0
    price: float = 0.0
    avg_price: float = 0.0
    volume: int = 0
    open_interest: int = 0


@dataclass(slots=True)
class ExTradeTick:
    hour: int = 0
    minute: int = 0
    second: int = 0
    price: int = 0
    volume: int = 0
    zeng_cang: int = 0
    nature: int = 0
    nature_name: str = ""
    direction: int = 0


@dataclass(slots=True)
class ExRangeKline:
    datetime: str = ""
    open: float = 0.0
    high: float = 0.0
    low: float = 0.0
    close: float = 0.0
    position: int = 0
    trade: int = 0
    settlement_price: float = 0.0
