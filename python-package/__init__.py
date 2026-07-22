from collections.abc import Iterable

from . import api, go


_generated_get_quote = api.Client.get_quote


def _get_quote(client: api.Client, codes: Iterable[str]):
    if isinstance(codes, str):
        codes = [codes]
    if not isinstance(codes, go.Slice_string):
        codes = go.Slice_string(codes)
    return _generated_get_quote(client, codes)


api.Client.get_quote = _get_quote

__all__ = ["api"]
