"""Generate selectable syntax-highlighted markup during the website build."""
from pygments import highlight
from pygments.formatters import HtmlFormatter
from pygments.lexers import get_lexer_by_name


def code_markup(text, language):
    lexer = get_lexer_by_name(language, stripnl=False, ensurenl=False)
    html = highlight(text, lexer, HtmlFormatter(nowrap=True))
    return html if text.endswith("\n") else html.removesuffix("\n")
